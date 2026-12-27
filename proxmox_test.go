package snapshot

import (
	"context"
	"crypto/x509"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

const fixture = `{"data":[{"type":"node","node":"a","status":"online","cpu":1,"maxcpu":2,"mem":2,"maxmem":4,"disk":10,"maxdisk":20},{"type":"node","node":"b","status":"online","cpu":0,"maxcpu":6,"mem":4,"maxmem":16,"disk":30,"maxdisk":80}]}`

func TestCluster(t *testing.T) {
	s := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.RequestURI() != "/api2/json/cluster/resources?type=node" || r.Header.Get("Authorization") != "PVEAPIToken=test=example" {
			t.Error("wrong request")
		}
		fmt.Fprint(w, fixture)
	}))
	defer s.Close()
	roots := x509.NewCertPool()
	roots.AddCert(s.Certificate())
	got, err := ReadCluster(context.Background(), s.URL, "test=example", roots, 2)
	if err != nil || got != (ClusterUsage{25, 30, 40, 2}) {
		t.Fatal(got, err)
	}
	for _, bad := range []string{strings.Replace(fixture, "online", "offline", 1), strings.Replace(fixture, "12", "", 1) + "!", strings.Replace(fixture, "1,", "null,", 1), strings.Replace(fixture, `"b"`, `"a"`, 1)} {
		if _, err := aggregateNodes([]byte(bad), 2); err == nil {
			t.Error("accepted incomplete readings")
		}
	}
	if _, err := aggregateNodes([]byte(fixture), 3); err == nil {
		t.Error("missing node")
	}
}
