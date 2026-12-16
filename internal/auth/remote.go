package auth

import (
	"context"
	"net/http"
)

type remoteKey struct{}

// WithRemote resolves each request's client address through proxies and
// carries it in the request's context, so every log line about the request
// names the same address.
func WithRemote(proxies Proxies, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), remoteKey{}, proxies.ClientIP(r))))
	})
}

// Remote is the client address WithRemote recorded, or "" if it has not run.
func Remote(ctx context.Context) string {
	addr, _ := ctx.Value(remoteKey{}).(string)
	return addr
}
