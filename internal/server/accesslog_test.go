package server

import (
	"bytes"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"strings"
	"testing"

	"github.com/aahoughton/smoot/internal/auth"
)

func TestRequestLogAddressAndLevel(t *testing.T) {
	proxies := auth.Proxies{netip.MustParsePrefix("192.0.2.1/32")}
	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/":
			http.Redirect(w, r, "/login?next=%2F", http.StatusSeeOther)
		case "/moved":
			http.Redirect(w, r, "/elsewhere", http.StatusSeeOther)
		case "/missing":
			http.NotFound(w, r)
		}
	})
	tests := []struct {
		name, path, peer, forwarded string
		level, remote               string
	}{
		{"login page through the proxy", "/login", "192.0.2.1:1", "203.0.113.9", "INFO", "203.0.113.9"},
		{"redirect to login", "/", "192.0.2.1:1", "203.0.113.9", "INFO", "203.0.113.9"},
		{"error from an untrusted peer", "/missing", "198.51.100.7:1", "203.0.113.9", "INFO", "198.51.100.7"},
		{"other redirect", "/moved", "192.0.2.1:1", "", "DEBUG", "192.0.2.1"},
		{"success", "/ok", "192.0.2.1:1", "203.0.113.9", "DEBUG", "203.0.113.9"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var buf bytes.Buffer
			l := slog.New(slog.NewTextHandler(&buf, &slog.HandlerOptions{Level: slog.LevelDebug}))
			r := httptest.NewRequestWithContext(t.Context(), http.MethodGet, tt.path, nil)
			r.RemoteAddr = tt.peer
			if tt.forwarded != "" {
				r.Header.Set("X-Forwarded-For", tt.forwarded)
			}
			auth.WithRemote(proxies, logRequests(l, next)).ServeHTTP(httptest.NewRecorder(), r)
			for _, want := range []string{"level=" + tt.level + " ", "remote=" + tt.remote + "\n"} {
				if !strings.Contains(buf.String(), want) {
					t.Errorf("log %q lacks %q", buf.String(), want)
				}
			}
		})
	}
}
