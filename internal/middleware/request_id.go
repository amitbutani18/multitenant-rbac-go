package middleware

import (
	"net/http"
	"unicode"

	"github.com/google/uuid"
	"github.com/rs/zerolog"

	"go-multitenant-rbac/internal/platform/requestctx"
)

const headerRequestID = "X-Request-ID"

// RequestID preserves a safe inbound request id or generates one, then attaches
// it to the response, the context, and the request logger.
func RequestID(log zerolog.Logger) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			id := r.Header.Get(headerRequestID)
			if !validRequestID(id) {
				id = uuid.NewString()
			}
			w.Header().Set(headerRequestID, id)

			ctx := requestctx.WithID(r.Context(), id)
			ctx = log.With().Str("request_id", id).Logger().WithContext(ctx)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func validRequestID(id string) bool {
	if len(id) == 0 || len(id) > 64 {
		return false
	}
	for _, r := range id {
		if unicode.IsLetter(r) || unicode.IsDigit(r) || r == '-' || r == '_' {
			continue
		}
		return false
	}
	return true
}
