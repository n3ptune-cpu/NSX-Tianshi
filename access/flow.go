package access

import (
	"context"
	"net/http"
	"net/netip"
	"tianshi/internal/membership"
	"time"
)

func (g *gate) clean(now time.Time) {
	for k, v := range g.starts {
		if !now.Before(v.until) {
			delete(g.starts, k)
		}
	}
	for k, v := range g.pending {
		if !now.Before(v.until) {
			delete(g.pending, k)
		}
	}
	for k, v := range g.sessions {
		if !now.Before(v.until) {
			delete(g.sessions, k)
		}
	}
}
func (g *gate) begin(w http.ResponseWriter, r *http.Request) {
	// accepts has already validated the peer and any trusted proxy header.
	peer, err := netip.ParseAddrPort(r.RemoteAddr)
	if err != nil {
		http.Error(w, "Forbidden", 403)
		return
	}
	client := peer.Addr().Unmap()
	if g.proxies[client] {
		client, err = netip.ParseAddr(r.Header.Get("X-Real-IP"))
		if err != nil {
			http.Error(w, "Forbidden", 403)
			return
		}
		client = client.Unmap()
	}
	if client.Is6() {
		client = netip.PrefixFrom(client, 64).Masked().Addr()
	}
	flow := random()
	now := time.Now()
	l := login{client: client, state: random(), nonce: random(), verifier: random(), until: now.Add(5 * time.Minute)}
	g.mu.Lock()
	g.clean(now)
	window := g.starts[client]
	outstanding := 0
	for _, p := range g.pending {
		if p.client == client {
			outstanding++
		}
	}
	if len(g.pending) >= 512 || outstanding >= 8 || window.starts >= 12 || (window.starts == 0 && len(g.starts) >= 4096) {
		g.mu.Unlock()
		http.Error(w, "Busy", 429)
		return
	}
	if g.starts == nil {
		g.starts = make(map[netip.Addr]loginWindow)
	}
	if window.starts == 0 {
		window.until = now.Add(time.Minute)
	}
	window.starts++
	g.starts[client] = window
	g.pending[flow] = l
	g.mu.Unlock()
	ctx, cancel := context.WithTimeout(r.Context(), 8*time.Second)
	defer cancel()
	target, err := g.id.start(ctx, l.state, l.nonce, l.verifier)
	if err != nil {
		g.mu.Lock()
		delete(g.pending, flow)
		g.mu.Unlock()
		http.Error(w, "Sign-in unavailable", 503)
		return
	}
	cookie(w, flowCookie, flow, 300)
	http.Redirect(w, r, target, 303)
}
func (g *gate) callback(w http.ResponseWriter, r *http.Request) {
	flow := key(r, flowCookie)
	q := r.URL.Query()
	g.mu.Lock()
	l, ok := g.pending[flow]
	if ok && q.Get("state") == l.state {
		delete(g.pending, flow)
	}
	g.mu.Unlock()
	if !ok || !time.Now().Before(l.until) || len(q["state"]) != 1 || q.Get("state") != l.state || len(q["code"]) != 1 || q.Get("code") == "" || q.Has("error") {
		http.Error(w, "Sign-in rejected", 403)
		return
	}
	cookie(w, flowCookie, "", -1)
	ctx, cancel := context.WithTimeout(r.Context(), 10*time.Second)
	defer cancel()
	sub, exp, groups, displayName, err := g.id.finish(ctx, q.Get("code"), l.nonce, l.verifier)
	now := time.Now()
	if err != nil || !exp.After(now) {
		http.Error(w, "Sign-in rejected", 403)
		return
	}
	generation, ok := g.authorization(membership.With(ctx, groups), sub)
	if !ok {
		http.Error(w, "Sign-in rejected", 403)
		return
	}
	ttl := time.Hour
	if groups != nil {
		ttl = 5 * time.Minute
	}
	if limit := now.Add(ttl); exp.After(limit) {
		exp = limit
	}
	sid := random()
	g.mu.Lock()
	g.clean(now)
	if len(g.sessions) >= 256 {
		g.mu.Unlock()
		http.Error(w, "Busy", 429)
		return
	}
	delete(g.sessions, key(r, sessionCookie))
	g.sessions[sid] = session{displayName: displayName, groups: groups, subject: sub, until: exp, generation: generation}
	g.mu.Unlock()
	cookie(w, sessionCookie, sid, max(1, int(exp.Sub(now).Seconds())))
	http.Redirect(w, r, "/manage/", 303)
}
