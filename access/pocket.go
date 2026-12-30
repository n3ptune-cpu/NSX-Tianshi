package access

import (
	"context"
	"errors"
	"net/http"
	"net/url"
	"sync"
	"tianshi/internal/membership"
	"time"

	"github.com/coreos/go-oidc/v3/oidc"
	"golang.org/x/oauth2"
)

type pocket struct {
	config   Config
	client   *http.Client
	mu       sync.Mutex
	provider *oidc.Provider
	oauth    *oauth2.Config
}

// New requires a dedicated confidential OIDC client and an explicit
// issuer-scoped administrator list. No discovery traffic until the first login.
func New(c Config, routes Routes) (http.Handler, error) {
	if !httpsOrigin(c.Issuer) || c.ClientID == "" || c.ClientSecret == "" {
		return nil, invalid
	}
	client := &http.Client{Timeout: 8 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	g, err := newGate(c, routes, &pocket{config: c, client: client})
	if err != nil {
		return nil, err
	}
	return g, nil
}

func (p *pocket) discover(ctx context.Context) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.provider != nil {
		return nil
	}
	provider, err := oidc.NewProvider(oidc.ClientContext(ctx, p.client), p.config.Issuer)
	if err != nil {
		return err
	}
	var discovery struct {
		Keys string `json:"jwks_uri"`
	}
	if provider.Claims(&discovery) != nil {
		return invalid
	}
	endpoint := provider.Endpoint()
	for _, raw := range []string{endpoint.AuthURL, endpoint.TokenURL, discovery.Keys} {
		u, err := url.Parse(raw)
		if err != nil || u.User != nil || u.Scheme+"://"+u.Host != p.config.Issuer || u.Fragment != "" {
			return invalid
		}
	}
	p.oauth = &oauth2.Config{ClientID: p.config.ClientID, ClientSecret: p.config.ClientSecret,
		RedirectURL: p.config.Origin + "/auth/callback", Endpoint: endpoint, Scopes: []string{oidc.ScopeOpenID, "profile"}}
	if p.config.UseGroups || len(p.config.AdminGroups) > 0 {
		p.oauth.Scopes = append(p.oauth.Scopes, "groups")
	}
	p.provider = provider
	return nil
}
func (p *pocket) start(ctx context.Context, state, nonce, verifier string) (string, error) {
	if err := p.discover(ctx); err != nil {
		return "", err
	}
	return p.oauth.AuthCodeURL(state, oidc.Nonce(nonce), oauth2.S256ChallengeOption(verifier)), nil
}
func (p *pocket) finish(ctx context.Context, code, nonce, verifier string) (string, time.Time, membership.Groups, string, error) {
	if err := p.discover(ctx); err != nil {
		return "", time.Time{}, nil, "", err
	}
	ctx = oidc.ClientContext(ctx, p.client)
	tok, err := p.oauth.Exchange(ctx, code, oauth2.VerifierOption(verifier))
	if err != nil {
		return "", time.Time{}, nil, "", errors.New("exchange failed")
	}
	raw, ok := tok.Extra("id_token").(string)
	if !ok {
		return "", time.Time{}, nil, "", invalid
	}
	token, err := p.provider.Verifier(&oidc.Config{ClientID: p.config.ClientID}).Verify(ctx, raw)
	if err != nil || token.Issuer != p.config.Issuer || token.Nonce != nonce || nonce == "" || len(token.Audience) != 1 || token.Subject == "" {
		return "", time.Time{}, nil, "", invalid
	}
	var claims struct {
		Party string `json:"azp"`
	}
	if token.Claims(&claims) != nil || claims.Party != "" && claims.Party != p.config.ClientID {
		return "", time.Time{}, nil, "", invalid
	}
	var groups membership.Groups
	if p.config.UseGroups || len(p.config.AdminGroups) > 0 {
		var payload struct {
			Groups []string `json:"groups"`
		}
		if token.Claims(&payload) != nil || len(payload.Groups) > 256 {
			return "", time.Time{}, nil, "", invalid
		}
		groups = membership.Groups{}
		for _, name := range payload.Groups {
			if !validGroup(name) {
				return "", time.Time{}, nil, "", invalid
			}
			groups[name] = true
		}
	}
	// Profile claims are optional and used only for display.
	var profile struct {
		Username string `json:"preferred_username"`
		Name     string `json:"name"`
	}
	display := ""
	if token.Claims(&profile) == nil {
		for _, v := range []string{profile.Username, profile.Name} {
			if validGroup(v) && len(v) <= 128 {
				display = v
				break
			}
		}
	}
	return token.Subject, token.Expiry, groups, display, nil
}
