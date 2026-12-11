package site

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"maps"
	"os"
	"strings"
	"sync"

	"itsy/internal/appapi"
	"itsy/internal/appmanager"
	"itsy/internal/contact"
	"itsy/internal/localenv"
	"itsy/internal/mailer"
)

// AppSource is either a single source string (a local package name under
// itsy/apps/<name>/ or an HTTP/HTTPS service origin) or a non-empty map from
// environment name to source string.
type AppSource struct {
	Single string
	ByEnv  map[string]string
}

func validateSourceTarget(value string) error {
	if strings.Contains(value, "://") {
		_, err := appapi.ValidateEndpoint(value)
		return err
	}
	if !appapi.ValidPackageName(value) {
		return fmt.Errorf("app source %q must be a local package name or an HTTPS/loopback URL", value)
	}
	return nil
}

func (s *AppSource) UnmarshalJSON(raw []byte) error {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 {
		return fmt.Errorf("app source must be a string or an environment object")
	}
	switch trimmed[0] {
	case '"':
		var value string
		if err := json.Unmarshal(trimmed, &value); err != nil {
			return fmt.Errorf("app source must be a string or an environment object")
		}
		if err := validateSourceTarget(value); err != nil {
			return err
		}
		*s = AppSource{Single: value}
		return nil
	case '{':
		// Reject duplicate keys before unmarshaling into a map.
		dec := json.NewDecoder(bytes.NewReader(trimmed))
		tok, err := dec.Token()
		if err != nil || tok != json.Delim('{') {
			return fmt.Errorf("app source must be a string or an environment object")
		}
		seen := map[string]bool{}
		byEnv := map[string]string{}
		for dec.More() {
			keyTok, err := dec.Token()
			if err != nil {
				return fmt.Errorf("app source object is invalid")
			}
			env, ok := keyTok.(string)
			if !ok || seen[env] {
				return fmt.Errorf("app source has duplicate environment %q", env)
			}
			if !appapi.ValidEnv(env) {
				return fmt.Errorf("app source environment %q must be lowercase letters, digits, hyphens or underscores", env)
			}
			seen[env] = true
			var val string
			if err := dec.Decode(&val); err != nil {
				return fmt.Errorf("app source for environment %q must be a string", env)
			}
			if err := validateSourceTarget(val); err != nil {
				return fmt.Errorf("environment %q: %w", env, err)
			}
			byEnv[env] = val
		}
		if endTok, err := dec.Token(); err != nil || endTok != json.Delim('}') {
			return fmt.Errorf("app source object is invalid")
		}
		if _, err := dec.Token(); err != io.EOF {
			return fmt.Errorf("app source object is invalid")
		}
		if len(byEnv) == 0 {
			return fmt.Errorf("app source object must contain at least one environment")
		}
		*s = AppSource{ByEnv: byEnv}
		return nil
	default:
		return fmt.Errorf("app source must be a string or an environment object")
	}
}

func (s *AppSource) Resolve(env string) (value string, isURL bool, err error) {
	if s == nil {
		return "", false, fmt.Errorf("source is required")
	}
	if s.Single != "" {
		return s.Single, strings.Contains(s.Single, "://"), nil
	}
	value, ok := s.ByEnv[env]
	if !ok {
		return "", false, fmt.Errorf("no source configured for environment %q", env)
	}
	return value, strings.Contains(value, "://"), nil
}

func (s *AppSource) Equal(other *AppSource) bool {
	if s == nil || other == nil {
		return s == other
	}
	return s.Single == other.Single && maps.Equal(s.ByEnv, other.ByEnv)
}

type MiniApp struct {
	Path   string        `json:"path"`
	Source *AppSource    `json:"source,omitempty"`
	Email  contact.Email `json:"email"`
}

func sameAppConfig(a, b MiniApp) bool {
	return a.Path == b.Path && a.Email == b.Email && a.Source.Equal(b.Source)
}

// HasLocalCustomApps reports whether this project resolves any custom app to a
// local one-shot binary package that requires private runtime storage.
func (p *Project) HasLocalCustomApps() bool {
	return len(p.appPackages) > 0
}

// validateApps registers the built-in Blog and Contact apps plus custom apps
// resolved for p.Env (either a local one-shot binary under itsy/apps/<source>/
// or an external HTTP/HTTPS service). Loading never executes binaries or
// contacts remote URLs.
func (p *Project) validateApps(boundary *os.Root) error {
	var mounts []appapi.Mount
	assets := make([]string, 0, len(p.Assets))
	for route := range p.Assets {
		assets = append(assets, route)
	}
	p.appPackages = map[string]appPackage{}
	p.appURLs = map[string]string{}
	for name, cfg := range p.Apps {
		if name == "blog" {
			if cfg.Email != (contact.Email{}) || cfg.Source != nil {
				return fmt.Errorf("blog only accepts path")
			}
			mounts = append(mounts, appapi.Mount{Name: name, Path: cfg.Path})
			continue
		}
		if name == "contact" {
			if cfg.Source != nil {
				return fmt.Errorf("contact does not accept source")
			}
			if err := cfg.Email.Validate(); err != nil {
				return err
			}
			mounts = append(mounts, appapi.Mount{Name: name, Path: cfg.Path})
			if p.Pages[cfg.Path] == nil || p.Pages[cfg.Path+"/thank-you"] == nil {
				return fmt.Errorf("Contact needs pages at its path and path/thank-you")
			}
			continue
		}
		if cfg.Email.To != "" || cfg.Email.From != "" {
			return fmt.Errorf("app %q does not accept email settings", name)
		}
		if cfg.Source == nil {
			return fmt.Errorf("app %q requires source (a local package name, URL, or environment map)", name)
		}
		target, isURL, err := cfg.Source.Resolve(p.Env)
		if err != nil {
			return fmt.Errorf("app %q: %w", name, err)
		}
		if isURL {
			p.appURLs[name] = target
		} else {
			pkg, err := loadAppPackage(boundary, p.Root, p.RuntimeRoot, target, name)
			if err != nil {
				return err
			}
			p.appPackages[name] = pkg
		}
		mounts = append(mounts, appapi.Mount{Name: name, Path: cfg.Path})
		if p.Pages[cfg.Path] == nil {
			return fmt.Errorf("app %q needs a page at its path", name)
		}
	}
	return appapi.ValidateMounts(mounts, assets, []string{"/releases"})
}

type runningApp struct {
	mount    appapi.Mount
	config   MiniApp
	manager  *appmanager.Manager
	delivery *contact.Delivery
	pkg      appPackage
	url      string
}

// samePackage reports whether a prepared app still matches the loaded package.
// A changed executable or manifest fails closed until the next restart.
func samePackage(running, loaded appPackage) bool {
	return running.Version == loaded.Version && running.Hash == loaded.Hash && running.Size == loaded.Size && running.Executable == loaded.Executable
}

type appState struct {
	sync.RWMutex
	running map[string]*runningApp
	flashes flashStore
}

// StartApps is called only by an actual dev/host run, never read-only loading.
// Local binaries are frozen and prepared without spawning idle processes;
// external HTTP apps initialize their authenticated clients.
func (s *Server) StartApps(ctx context.Context, sender mailer.Sender, budget *contact.Budget) func() {
	s.mu.RLock()
	p := s.project
	s.mu.RUnlock()
	s.apps.Lock()
	defer s.apps.Unlock()
	if s.apps.running != nil {
		return func() {}
	}
	var devEnv map[string]string
	if !s.production {
		if values, err := localenv.Read(p.Root); err == nil {
			devEnv = values
		} else if s.logger != nil {
			s.logger.Printf("Warning: could not read .env for app tokens: %s", err)
		}
	}
	lookupToken := func(key string) string {
		if value, ok := os.LookupEnv(key); ok {
			return value
		}
		return devEnv[key]
	}

	s.apps.running = map[string]*runningApp{}
	for name, cfg := range p.Apps {
		if name == "blog" {
			continue
		}
		var spec appmanager.Spec
		var delivery *contact.Delivery
		endpoint := p.appURLs[name]
		if name == "contact" {
			delivery = &contact.Delivery{Email: cfg.Email, Sender: sender, Budget: budget, Render: s.RenderEmail, BaseCtx: ctx}
			spec = appmanager.Spec{Name: name, Bundle: true}
		} else if endpoint != "" {
			envName := appapi.DefaultTokenEnv(name)
			token := lookupToken(envName)
			if !appapi.ValidToken(token) {
				if s.logger != nil {
					s.logger.Printf("App %s could not start: set %s to a secret token (32 to 256 printable characters).", name, envName)
				}
				s.apps.running[name] = &runningApp{mount: appapi.Mount{Name: name, Path: cfg.Path}, config: cfg, url: endpoint}
				continue
			}
			spec = appmanager.Spec{Name: name, URL: endpoint, Token: token}
		} else {
			pkg, ok := p.appPackages[name]
			if !ok {
				continue
			}
			spec = appmanager.Spec{Name: name, Executable: pkg.Executable, RuntimeRoot: p.RuntimeRoot, Storage: pkg.Storage, Hash: pkg.Hash, Size: pkg.Size}
		}
		manager, err := appmanager.Start(ctx, spec, s.logger)
		if err != nil && s.logger != nil {
			s.logger.Printf("App %s could not start: %s", name, err)
		}
		s.apps.running[name] = &runningApp{mount: appapi.Mount{Name: name, Path: cfg.Path}, config: cfg, manager: manager, delivery: delivery, pkg: p.appPackages[name], url: endpoint}
	}
	return func() {
		s.apps.Lock()
		running := s.apps.running
		s.apps.running = nil
		s.apps.Unlock()
		for _, app := range running {
			if app.manager != nil {
				app.manager.Close()
			}
		}
	}
}

func (s *Server) appFor(p *Project, route string) (appapi.Mount, *runningApp, bool) {
	for name, cfg := range p.Apps {
		if name == "blog" {
			continue
		}
		if route == cfg.Path || strings.HasPrefix(route, cfg.Path+"/") {
			s.apps.RLock()
			running := s.apps.running[name]
			s.apps.RUnlock()
			if running != nil && (!sameAppConfig(running.config, cfg) || running.url != p.appURLs[name] || !samePackage(running.pkg, p.appPackages[name])) {
				running = nil
			}
			return appapi.Mount{Name: name, Path: cfg.Path}, running, true
		}
	}
	return appapi.Mount{}, nil, false
}

func decodeApps(raw json.RawMessage) (map[string]MiniApp, error) {
	if raw == nil {
		return nil, nil
	}
	if string(raw) == "null" {
		return nil, fmt.Errorf("apps must be an object")
	}
	d := json.NewDecoder(strings.NewReader(string(raw)))
	d.DisallowUnknownFields()
	var configs map[string]MiniApp
	if err := d.Decode(&configs); err != nil {
		return nil, fmt.Errorf("apps must contain supported app settings: %w", err)
	}
	return configs, nil
}
