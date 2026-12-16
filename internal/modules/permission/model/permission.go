// Package model contains the global permission catalog.
package model

import (
	"time"

	"github.com/google/uuid"
)

const (
	UserCreate = "user:create"
	UserRead   = "user:read"
	UserUpdate = "user:update"
	UserDelete = "user:delete"
	RoleCreate = "role:create"
	RoleRead   = "role:read"
	RoleUpdate = "role:update"
	RoleDelete = "role:delete"
	AuditRead  = "audit:read"
)

type Permission struct {
	ID          uuid.UUID `json:"id"`
	Resource    string    `json:"resource"`
	Action      string    `json:"action"`
	Code        string    `json:"code"`
	Description string    `json:"description"`
	CreatedAt   time.Time `json:"created_at"`
}

func Code(resource, action string) string {
	return resource + ":" + action
}
