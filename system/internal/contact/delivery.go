package contact

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"time"

	contactapp "itsy/apps/contact"
	"itsy/internal/mailer"
)

var (
	ErrInvalidSubmission  = errors.New("invalid contact submission")
	ErrNotAuthorized      = errors.New("contact delivery not authorized")
	ErrDeliveryFailed     = errors.New("could not confirm delivery")
	DeliveryFailurePrompt = "We couldn't confirm delivery. Please try again later or contact us directly."
)

type Email struct {
	To   string `json:"to"`
	From string `json:"from,omitempty"`
}

func (e Email) Validate() error {
	if !mailer.ValidAddress(e.To) {
		return fmt.Errorf("apps.contact.email.to must be one email address")
	}
	if e.From != "" && !mailer.ValidAddress(e.From) {
		return fmt.Errorf("apps.contact.email.from must be one email address")
	}
	return nil
}

// Delivery is a site-bound, single-use capability for the currently admitted
// visitor submission.
type Delivery struct {
	Email   Email
	Sender  mailer.Sender
	Budget  *Budget
	Render  func(string, map[string]string) (mailer.Message, error)
	BaseCtx context.Context
	mu      sync.Mutex
	ips     map[string]bucket
	window  bucket
	pending *contactapp.Submission
	parent  context.Context
	used    bool
}

func (d *Delivery) Reserve(ctx context.Context, ip string, s contactapp.Submission) (func(), bool) {
	d.mu.Lock()
	defer d.mu.Unlock()
	now := time.Now()
	if d.ips == nil {
		d.ips = map[string]bucket{}
	}
	for k, b := range d.ips {
		if !now.Before(b.until) {
			delete(d.ips, k)
		}
	}
	if !now.Before(d.window.until) {
		d.window = bucket{until: now.Add(time.Hour)}
	}
	b, exists := d.ips[ip]
	if !exists {
		b = bucket{until: now.Add(15 * time.Minute)}
	}
	if d.pending != nil || d.window.count >= 20 || b.count >= 3 || (!exists && len(d.ips) >= 1024) {
		return nil, false
	}
	b.count++
	d.ips[ip] = b
	d.window.count++
	parent, cancel := context.WithCancel(ctx)
	d.pending = &s
	d.parent = parent
	d.used = false
	return func() {
		cancel()
		d.mu.Lock()
		d.pending = nil
		d.parent = nil
		d.used = false
		d.mu.Unlock()
	}, true
}

// Deliver validates and sends the currently reserved single-use submission.
func (d *Delivery) Deliver(s contactapp.Submission) error {
	validated, invalid, spam := contactapp.Validate(map[string]any{
		"name":    s.Name,
		"email":   s.Email,
		"message": s.Message,
	})
	if len(invalid) != 0 || spam || validated != s {
		return ErrInvalidSubmission
	}
	d.mu.Lock()
	if d.pending == nil || *d.pending != s || d.used || d.parent.Err() != nil {
		d.mu.Unlock()
		return ErrNotAuthorized
	}
	d.used = true
	parent := d.parent
	d.mu.Unlock()
	if d.Email.Validate() != nil || d.Sender == nil || d.Render == nil || d.Budget == nil {
		return ErrDeliveryFailed
	}
	if !d.Budget.acquire(time.Now()) {
		return ErrDeliveryFailed
	}
	defer d.Budget.release()
	ctx, cancel := context.WithTimeout(parent, 10*time.Second)
	if d.BaseCtx != nil {
		stop := context.AfterFunc(d.BaseCtx, cancel)
		defer stop()
	}
	defer cancel()
	message, err := d.Render("contact", map[string]string{"name": s.Name, "address": s.Email, "message": s.Message})
	if err == nil {
		message.To = d.Email.To
		message.From = d.Email.From
		message.ReplyTo = s.Email
		message.Subject = "New website contact message"
		err = d.Sender.Send(ctx, message)
	}
	if err != nil {
		return ErrDeliveryFailed
	}
	return nil
}
