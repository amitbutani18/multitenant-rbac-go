// Package model contains global users and tenant memberships.
package model

import (
	"time"

	"github.com/google/uuid"
)

const (
	StatusActive   = "active"
	StatusDisabled = "disabled"
)

// User is a global identity. Email is unique across all tenants.
type User struct {
	ID              uuid.UUID
	Name            string
	Email           string
	PasswordHash    string
	Status          string
	IsPlatformAdmin bool
	CreatedAt       time.Time
	UpdatedAt       time.Time
	DeletedAt       *time.Time
}

type Member struct {
	ID               uuid.UUID  `json:"id"`
	MembershipID     uuid.UUID  `json:"membership_id"`
	Name             string     `json:"name"`
	Email            string     `json:"email"`
	Status           string     `json:"status"`
	MembershipStatus string     `json:"membership_status"`
	CreatedAt        time.Time  `json:"created_at"`
	UpdatedAt        time.Time  `json:"updated_at"`
	DeletedAt        *time.Time `json:"deleted_at,omitempty"`
}

type Membership struct {
	ID            uuid.UUID
	TenantID      uuid.UUID
	UserID        uuid.UUID
	Status        string
	DeletedAt     *time.Time
	Name          string
	Email         string
	UserStatus    string
	UserDeletedAt *time.Time
}
