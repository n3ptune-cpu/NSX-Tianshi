// Command tianshi runs exactly one role with a private per-role JSON credential.
package main

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
	"net/netip"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	app "tianshi"
	"tianshi/access"
	"tianshi/store"
)

type pageHook struct {
	SiteID, DiscordWebhookID, Token string
	Endpoint                        netip.AddrPort
}
type settings struct {
	PageRules                        []store.PageRule
	PageDiscord                      []pageHook
	Socket, Role, Database           string
	Listen                           netip.AddrPort
	Access                           access.Config
	Cluster                          *app.ClusterSource
	Integrations                     []app.Integration
	Targets                          []app.Target
	ProbePolicies                    map[string]app.ProbePolicy
	Webhook, Token, DiscordWebhookID string
	Endpoint                         netip.AddrPort
	Threshold, Parallelism           int
}

var invalid = errors.New("invalid settings")

const (
	control      = "/var/lib/tianshi/control"
	measurements = "/var/lib/tianshi/measurements"
	feed         = "/var/lib/tianshi/feed"
	assets       = "/usr/share/tianshi/"
)

func main() {
	if len(os.Args) != 2 || os.Getenv("CREDENTIALS_DIRECTORY") == "" {
		log.Fatal("expected one role and a systemd settings credential")
	}
	f, err := os.Open(filepath.Join(os.Getenv("CREDENTIALS_DIRECTORY"), "settings"))
	if err != nil {
		log.Fatal("missing settings")
	}
	var s settings
	d := json.NewDecoder(f)
	d.DisallowUnknownFields()
	if d.Decode(&s) != nil || d.Decode(new(any)) != io.EOF {
		log.Fatal("invalid settings")
	}
	f.Close()
	if err := s.loadPagePolicy(os.Args[1], os.Getenv("CREDENTIALS_DIRECTORY")); err != nil {
		log.Fatal("invalid page policy credential or conflicting inline rules")
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := run(ctx, os.Args[1], s); err != nil && ctx.Err() == nil {
		log.Fatal("service failed, check role settings and dependencies")
	}
}

// A single operator-owned credential can replace the two inline rule lists.
// Never merge sources or fall back to inline rules on a failed read.
func (s *settings) loadPagePolicy(role, dir string) error {
	f, err := os.Open(filepath.Join(dir, "page-policy"))
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	defer f.Close()
	if (role != "core" && role != "monitor") || s.PageRules != nil {
		return invalid
	}
	var policy struct{ PageRules []store.PageRule }
	d := json.NewDecoder(f)
	d.DisallowUnknownFields()
	if d.Decode(&policy) != nil || d.Decode(new(any)) != io.EOF || policy.PageRules == nil {
		return invalid
	}
	if _, err := store.PageBudgets(policy.PageRules); err != nil {
		return err
	}
	s.PageRules = policy.PageRules
	return nil
}

func run(ctx context.Context, role string, s settings) error {
	switch role {
	case "status":
		h, err := app.StatusFromFiles(os.DirFS(assets+"status"), os.DirFS(feed))
		if err != nil {
			return err
		}
		return serve(ctx, s.Listen, h, false)
	case "monitor":
		c, err := app.NewMonitor(control, s.Targets, s.ProbePolicies, s.Threshold, s.Parallelism)
		if err != nil {
			return err
		}
		if err := c.EnablePages(control, s.PageRules, s.Parallelism); err != nil {
			return err
		}
		if err := c.Export(measurements); err != nil {
			return err
		}
		done := make(chan error, 1)
		go func() { done <- c.RunLimited(ctx, 30*time.Second, s.Parallelism) }()
		tick := time.NewTicker(5 * time.Second)
		defer tick.Stop()
		for {
			select {
			case err := <-done:
				if removeErr := os.Remove(filepath.Join(measurements, "measurements.json")); removeErr != nil {
					log.Print("failed to clear handoff")
				}
				return err
			case <-tick.C:
				if c.Export(measurements) != nil {
					log.Print("measurement handoff failed")
				}
			}
		}
	case "core", "publisher", "notify", "migrate":
	default:
		return invalid
	}
	db, err := store.Open(ctx, s.Socket, s.Role, s.Database)
	if err != nil {
		return err
	}
	defer db.Close()
	switch role {
	case "migrate":
		return db.Migrate(ctx)
	case "core":
		if _, err := store.PageBudgets(s.PageRules); err != nil {
			return err
		}
		db.PageRules = s.PageRules
		if len(s.Access.Proxies) == 0 {
			return invalid
		}
		h, err := app.StartPrivate(ctx, s.Access, os.DirFS(assets+"home"), os.DirFS(assets+"management"), db, s.Cluster, s.Integrations...)
		if err != nil {
			return err
		}
		return serve(ctx, s.Listen, h, true)
	case "publisher":
		var nextPrune time.Time
		return repeat(ctx, 30*time.Second, func() error {
			if time.Now().After(nextPrune) {
				if db.Prune(ctx) == nil {
					nextPrune = time.Now().Add(time.Hour)
				} else {
					log.Print("history retention failed")
				}
			}
			return errors.Join(app.PublishControl(ctx, db, control), app.Ingest(ctx, db, measurements, feed))
		})
	case "notify":
		factory, destination := app.Webhook, s.Webhook
		if s.DiscordWebhookID != "" {
			if s.Webhook != "" {
				return invalid
			}
			factory, destination = app.DiscordWebhook, s.DiscordWebhookID
		}
		send, err := factory(destination, s.Endpoint, s.Token)
		if err != nil {
			return err
		}
		pages := map[string]func(context.Context, store.Alert) error{}
		used := map[string]bool{s.DiscordWebhookID: true}
		for _, h := range s.PageDiscord {
			if h.SiteID == "" || pages[h.SiteID] != nil || used[h.DiscordWebhookID] {
				return invalid
			}
			hook, err := app.DiscordWebhook(h.DiscordWebhookID, h.Endpoint, h.Token)
			if err != nil {
				return invalid
			}
			pages[h.SiteID] = hook
			used[h.DiscordWebhookID] = true
		}
		for ctx.Err() == nil {
			claimed, err := db.DeliverRouted(ctx, send, pages)
			delay := 2 * time.Second
			if claimed {
				delay = 500 * time.Millisecond
			}
			if err != nil && ctx.Err() == nil {
				log.Print("notification delivery failed")
			}
			select {
			case <-ctx.Done():
			case <-time.After(delay):
			}
		}
		return ctx.Err()
	}
	return invalid
}

func repeat(ctx context.Context, interval time.Duration, action func() error) error {
	tick := time.NewTicker(interval)
	defer tick.Stop()
	for ctx.Err() == nil {
		if action() != nil && ctx.Err() == nil {
			log.Print("background operation failed")
		}
		select {
		case <-ctx.Done():
		case <-tick.C:
		}
	}
	return ctx.Err()
}

// Status uses a local proxy. Private traffic requires a dedicated proxy client CA.
func serve(ctx context.Context, addr netip.AddrPort, h http.Handler, private bool) error {
	if !addr.IsValid() || addr.Addr().IsUnspecified() || addr.Port() == 0 || (!private && !addr.Addr().IsLoopback()) {
		return invalid
	}
	srv := &http.Server{Addr: addr.String(), Handler: h, ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout: 15 * time.Second, WriteTimeout: 20 * time.Second, IdleTimeout: time.Minute,
		ErrorLog: log.New(io.Discard, "", 0)}
	done := make(chan error, 1)
	if private {
		dir := os.Getenv("CREDENTIALS_DIRECTORY")
		pem, err := os.ReadFile(filepath.Join(dir, "proxy-ca"))
		roots := x509.NewCertPool()
		if err != nil || !roots.AppendCertsFromPEM(pem) {
			return invalid
		}
		srv.TLSConfig = &tls.Config{MinVersion: tls.VersionTLS13, ClientCAs: roots, ClientAuth: tls.RequireAndVerifyClientCert}
		go func() {
			done <- srv.ListenAndServeTLS(filepath.Join(dir, "server-cert"), filepath.Join(dir, "server-key"))
		}()
	} else {
		go func() { done <- srv.ListenAndServe() }()
	}
	select {
	case err := <-done:
		return err
	case <-ctx.Done():
		shutdown, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		return srv.Shutdown(shutdown)
	}
}
