package contact

import (
	"context"
	"errors"
	"testing"
	"time"

	contactapp "itsy/apps/contact"
	"itsy/internal/mailer"
)

type sendFunc func(context.Context, mailer.Message) error

func (f sendFunc) Send(c context.Context, m mailer.Message) error { return f(c, m) }

var submission = contactapp.Submission{Name: "Visitor", Email: "visitor@example.test", Message: "Hello"}

func delivery(sender mailer.Sender) *Delivery {
	return &Delivery{Email: Email{To: "owner@example.test", From: "support@example.test"}, Sender: sender, Budget: &Budget{}, Render: func(_ string, fields map[string]string) (mailer.Message, error) {
		return mailer.Message{Text: fields["message"]}, nil
	}}
}

func TestDeliveryAndLimits(t *testing.T) {
	calls := 0
	d := delivery(sendFunc(func(ctx context.Context, m mailer.Message) error {
		calls++
		if m.To != "owner@example.test" || m.From != "support@example.test" || m.ReplyTo != submission.Email || m.Text != "Hello" {
			t.Fatal(m)
		}
		if _, ok := ctx.Deadline(); !ok {
			t.Fatal("missing deadline")
		}
		return nil
	}))
	if err := d.Deliver(submission); !errors.Is(err, ErrNotAuthorized) {
		t.Fatal("unreserved notification", err)
	}
	for i := 0; i < 4; i++ {
		release, ok := d.Reserve(context.Background(), "127.0.0.1", submission)
		if i == 3 {
			if ok {
				release()
				t.Fatal("missing IP limit")
			}
			break
		}
		if !ok {
			t.Fatal("early limit")
		}
		other := submission
		other.Message = "Other"
		if err := d.Deliver(other); !errors.Is(err, ErrNotAuthorized) {
			t.Fatal("changed submission", err)
		}
		if err := d.Deliver(submission); err != nil {
			t.Fatal(err)
		}
		if err := d.Deliver(submission); !errors.Is(err, ErrNotAuthorized) {
			t.Fatal("duplicate notification", err)
		}
		release()
	}
	if calls != 3 {
		t.Fatal(calls)
	}
}

func TestFailureIsSingleUse(t *testing.T) {
	d := delivery(sendFunc(func(context.Context, mailer.Message) error { return errors.New("secret provider response") }))
	release, ok := d.Reserve(context.Background(), "127.0.0.1", submission)
	if !ok {
		t.Fatal("reserve")
	}
	defer release()
	if err := d.Deliver(submission); !errors.Is(err, ErrDeliveryFailed) {
		t.Fatal(err)
	}
	if err := d.Deliver(submission); !errors.Is(err, ErrNotAuthorized) {
		t.Fatal("failed delivery was retried", err)
	}
}

func TestConcurrentRequestsAndCancellation(t *testing.T) {
	started := make(chan struct{})
	d := delivery(sendFunc(func(ctx context.Context, _ mailer.Message) error { close(started); <-ctx.Done(); return ctx.Err() }))
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	release, ok := d.Reserve(ctx, "127.0.0.1", submission)
	if !ok {
		t.Fatal("reserve")
	}
	defer release()
	done := make(chan error, 1)
	go func() { done <- d.Deliver(submission) }()
	<-started
	if undo, ok := d.Reserve(ctx, "127.0.0.2", submission); ok {
		undo()
		t.Fatal("concurrent submission admitted")
	}
	cancel()
	if err := <-done; !errors.Is(err, ErrDeliveryFailed) {
		t.Fatal(err)
	}
	if d.Budget.active != 0 {
		t.Fatal("capacity leaked")
	}
}

func TestInvalidCapabilityAndConfig(t *testing.T) {
	d := delivery(sendFunc(func(context.Context, mailer.Message) error { t.Fatal("sent rejected request"); return nil }))
	for _, bad := range []contactapp.Submission{
		{},
		{Name: "Visitor", Email: "bad", Message: "Hello"},
		{Name: " Visitor ", Email: "visitor@example.test", Message: "Hello"},
	} {
		if err := d.Deliver(bad); !errors.Is(err, ErrInvalidSubmission) {
			t.Fatal(bad, err)
		}
	}
	for _, value := range []string{"", "Owner <owner@example.test>", "a@example.test\r\nBcc: evil@example.test", "invalid"} {
		if (Email{To: value}).Validate() == nil {
			t.Fatal(value)
		}
	}
	if (Email{To: "owner@example.test", From: "invalid"}).Validate() == nil {
		t.Fatal("invalid from")
	}
}

func TestBudget(t *testing.T) {
	b := &Budget{}
	now := time.Now()
	for i := 0; i < 4; i++ {
		if !b.acquire(now) {
			t.Fatal("early limit")
		}
	}
	if b.acquire(now) {
		t.Fatal("concurrency limit")
	}
	for i := 0; i < 4; i++ {
		b.release()
	}
	for i := 4; i < 200; i++ {
		if !b.acquire(now) {
			t.Fatal(i)
		}
		b.release()
	}
	if b.acquire(now) {
		t.Fatal("hourly limit")
	}
	if !b.acquire(now.Add(time.Hour)) {
		t.Fatal("did not recover")
	}
	b.release()
}
