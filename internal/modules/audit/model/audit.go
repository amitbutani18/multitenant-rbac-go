// Package model contains immutable audit events.
package model

import (
	"encoding/json"
	"time"

	"github.com/google/uuid"
)

const (
	ActionLoginSuccess     = "auth.login.success"
	ActionLoginFailure     = "auth.login.failure"
	ActionLogout           = "auth.logout"
	ActionRefreshReuse     = "auth.refresh.reuse"
	ActionUserCreate       = "user.create"
	ActionUserUpdate       = "user.update"
	ActionUserDelete       = "user.delete"
	ActionUserRestore      = "user.restore"
	ActionRoleCreate       = "role.create"
	ActionRoleUpdate       = "role.update"
	ActionRoleDelete       = "role.delete"
	ActionRoleAssign       = "role.assign"
	ActionRoleRemove       = "role.remove"
	ActionPermissionGrant  = "permission.grant"
	ActionPermissionRevoke = "permission.revoke"
	ActionTenantCreate     = "tenant.create"
	ActionTenantUpdate     = "tenant.update"
	ActionTenantActivate   = "tenant.activate"
	ActionTenantSuspend    = "tenant.suspend"
)

type Event struct {
	TenantID    *uuid.UUID
	ActorUserID *uuid.UUID
	Action      string
	TargetType  string
	TargetID    *uuid.UUID
	Metadata    any
	IPAddress   string
	UserAgent   string
}

type Record struct {
	ID          uuid.UUID       `json:"id"`
	TenantID    *uuid.UUID      `json:"tenant_id,omitempty"`
	ActorUserID *uuid.UUID      `json:"actor_user_id,omitempty"`
	Action      string          `json:"action"`
	TargetType  string          `json:"target_type"`
	TargetID    *uuid.UUID      `json:"target_id,omitempty"`
	Metadata    json.RawMessage `json:"metadata"`
	IPAddress   string          `json:"ip_address"`
	UserAgent   string          `json:"user_agent"`
	CreatedAt   time.Time       `json:"created_at"`
}
