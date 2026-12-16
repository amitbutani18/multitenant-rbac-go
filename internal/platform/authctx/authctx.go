// Package authctx stores the authenticated principal on a request context.
package authctx

import (
	"context"
	"time"

	"github.com/google/uuid"
)

type key struct{}

type Principal struct {
	UserID       uuid.UUID
	TenantID     uuid.UUID
	MembershipID uuid.UUID
	JTI          string
	ExpiresAt    time.Time
	Type         string
}

func With(ctx context.Context, principal Principal) context.Context {
	return context.WithValue(ctx, key{}, principal)
}

func From(ctx context.Context) (Principal, bool) {
	principal, ok := ctx.Value(key{}).(Principal)
	return principal, ok
}
