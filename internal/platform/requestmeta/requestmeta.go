// Package requestmeta stores request client details for audit records.
package requestmeta

import (
	"context"
	"net"
	"net/http"
)

type key struct{}

type Meta struct {
	IP        string
	UserAgent string
}

func Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		meta := Meta{IP: clientIP(r), UserAgent: r.UserAgent()}
		next.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), key{}, meta)))
	})
}

func From(ctx context.Context) Meta {
	meta, _ := ctx.Value(key{}).(Meta)
	return meta
}

func clientIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}
