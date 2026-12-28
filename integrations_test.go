package snapshot

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHomeProviders(t *testing.T) {
	for _, tc := range []struct{ provider, body, want string }{
		{"adguard", `{"num_dns_queries":100,"num_blocked_filtering":7}`, "7.0% blocked"},
		{"pihole", `{"queries":{"total":100,"blocked":8}}`, "8.0% blocked"},
		{"plex", `{"MediaContainer":{"size":1,"Metadata":[{"Session":{"bandwidth":2000}}]}}`, "2.0 Mbps"},
		{"jellyfin", `[{"NowPlayingItem":{},"UserName":"private"}]`, "Streams 1"},
		{"portainer", `[{"State":"running"},{"State":"exited"}]`, "Inactive 1"},
		{"truenas", `[{"healthy":true,"allocated":50,"size":100}]`, "50.0% used"},
		{"radarr", `[{"hasFile":false}]`, "Missing 1"},
		{"sonarr", `[{"statistics":{"episodeCount":4,"episodeFileCount":2}}]`, "Missing episodes 2"},
		{"homeassistant", `[{"entity_id":"automation.private","state":"on"}]`, "Enabled automations 1"},
		{"qbittorrent", `[{"dlspeed":1200000,"upspeed":0}]`, "1.2 MB/s"},
	} {
		got := strings.Join(cardStats(tc.provider, []byte(tc.body)), " ")
		if !strings.Contains(got, tc.want) || strings.Contains(got, "private") {
			t.Error(tc.provider, got)
		}
	}
	if cardStats("adguard", []byte("{}")) != nil {
		t.Fatal("missing data appeared healthy")
	}
}

func TestProxmoxHostCard(t *testing.T) {
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api2/json/nodes/north/status" || r.Header.Get("Authorization") != "PVEAPIToken=fixture" {
			t.Error("wrong node request")
		}
		fmt.Fprint(w, `{"data":{"cpu":0.23,"memory":{"used":2,"total":4},"rootfs":{"used":1,"total":4}}}`)
	}))
	defer server.Close()
	src := Integration{Provider: "proxmox", Node: "north", ServiceID: "host", Origin: server.URL, Endpoint: server.Listener.Addr().String(), Secret: "fixture"}
	if !validIntegrations([]Integration{src}) {
		t.Fatal("valid node rejected")
	}
	if got := strings.Join(src.fetch(context.Background(), server.Client()), " "); got != "CPU 23% RAM 50% Disk 25%" {
		t.Fatal(got)
	}
	src.Node = "../north"
	if validIntegrations([]Integration{src}) {
		t.Fatal("accepted node path")
	}
}

func TestLibraryCards(t *testing.T) {
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/api/v3/series", "/api/v3/movie", "/Sessions":
			fmt.Fprint(w, "[]")
		case "/api/v3/queue":
			fmt.Fprint(w, `{"totalRecords":3}`)
		case "/Items/Counts":
			fmt.Fprint(w, `{"MovieCount":12,"SeriesCount":4}`)
		default:
			t.Error(r.URL.Path)
		}
	}))
	defer server.Close()
	for provider, want := range map[string]string{"sonarr": "Queued 3", "radarr": "Queued 3", "jellyfin": "Movies 12 Series 4"} {
		src := Integration{Provider: provider, Origin: server.URL, Secret: "fixture"}
		if got := strings.Join(src.fetch(context.Background(), server.Client()), " "); !strings.Contains(got, want) {
			t.Error(provider, got)
		}
	}
}

func TestAdGuardCard(t *testing.T) {
	server := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		user, password, ok := r.BasicAuth()
		if !ok || user != "sample" || password != "fixture" || r.URL.Path != "/control/stats" {
			t.Error("wrong request")
		}
		fmt.Fprint(w, `{"num_dns_queries":50,"num_blocked_filtering":10,"top_clients":["private"]}`)
	}))
	defer server.Close()
	src := Integration{ServiceID: "dns", Provider: "adguard", Origin: server.URL, Endpoint: server.Listener.Addr().String(), Username: "sample", Secret: "fixture"}
	if !validIntegrations([]Integration{src}) {
		t.Fatal("invalid fixture")
	}
	if got := strings.Join(src.fetch(context.Background(), server.Client()), " "); got != "Queries 50 Blocked 10 20.0% blocked" {
		t.Fatal(got)
	}
	src.Origin += "/arbitrary"
	if validIntegrations([]Integration{src}) {
		t.Fatal("accepted custom path")
	}
}
