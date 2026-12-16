// Package model contains authentication results.
package model

import "github.com/google/uuid"

type Membership struct {
	MembershipID uuid.UUID `json:"membership_id"`
	TenantID     uuid.UUID `json:"tenant_id"`
	TenantName   string    `json:"tenant_name"`
	TenantCode   string    `json:"tenant_code"`
}

type Session struct {
	AccessToken    string       `json:"access_token,omitempty"`
	RefreshToken   string       `json:"refresh_token,omitempty"`
	PlatformToken  string       `json:"platform_token,omitempty"`
	SelectionToken string       `json:"selection_token,omitempty"`
	ExpiresIn      int64        `json:"expires_in,omitempty"`
	TokenType      string       `json:"token_type"`
	Memberships    []Membership `json:"memberships,omitempty"`
}

type AccessContext struct {
	MembershipStatus string
	MembershipGone   bool
	TenantStatus     string
	TenantGone       bool
	UserStatus       string
	UserGone         bool
	PlatformAdmin    bool
}
