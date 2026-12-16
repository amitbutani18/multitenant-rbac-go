// Package jwt issues and validates signed tokens.
package jwt

import (
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

const (
	TypeAccess   = "access"
	TypePlatform = "platform"
	TypeSelect   = "select"
)

type Claims struct {
	jwt.RegisteredClaims
	TenantID     string `json:"tenant_id,omitempty"`
	MembershipID string `json:"membership_id,omitempty"`
	Typ          string `json:"typ"`
}

type Manager struct {
	secret       []byte
	issuer       string
	accessTTL    time.Duration
	refreshTTL   time.Duration
	selectionTTL time.Duration
	now          func() time.Time
}

type Config struct {
	Secret       string
	Issuer       string
	AccessTTL    time.Duration
	RefreshTTL   time.Duration
	SelectionTTL time.Duration
}

// New returns a manager. Secret must already be validated by config loading.
func New(cfg Config) *Manager {
	return &Manager{
		secret:       []byte(cfg.Secret),
		issuer:       cfg.Issuer,
		accessTTL:    cfg.AccessTTL,
		refreshTTL:   cfg.RefreshTTL,
		selectionTTL: cfg.SelectionTTL,
		now:          time.Now,
	}
}

func (m *Manager) AccessTTL() time.Duration { return m.accessTTL }

func (m *Manager) RefreshTTL() time.Duration { return m.refreshTTL }

func (m *Manager) IssueAccess(userID, tenantID, membershipID uuid.UUID) (string, Claims, error) {
	claims := m.base(userID, TypeAccess, m.accessTTL)
	claims.TenantID = tenantID.String()
	claims.MembershipID = membershipID.String()
	signed, err := m.sign(claims)
	return signed, claims, err
}

func (m *Manager) IssuePlatform(userID uuid.UUID) (string, Claims, error) {
	claims := m.base(userID, TypePlatform, m.accessTTL)
	signed, err := m.sign(claims)
	return signed, claims, err
}

func (m *Manager) IssueSelection(userID uuid.UUID) (string, Claims, error) {
	claims := m.base(userID, TypeSelect, m.selectionTTL)
	signed, err := m.sign(claims)
	return signed, claims, err
}

func (m *Manager) Parse(token, typ string) (Claims, error) {
	claims := Claims{}
	parsed, err := jwt.ParseWithClaims(token, &claims, func(token *jwt.Token) (any, error) {
		if token.Method != jwt.SigningMethodHS256 {
			return nil, fmt.Errorf("unexpected signing method")
		}
		return m.secret, nil
	}, jwt.WithIssuer(m.issuer), jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}))
	if err != nil || !parsed.Valid {
		return Claims{}, errors.New("invalid token")
	}
	if claims.Typ != typ {
		return Claims{}, errors.New("invalid token type")
	}
	if claims.Subject == "" || claims.ID == "" {
		return Claims{}, errors.New("invalid token")
	}
	return claims, nil
}

func (m *Manager) base(userID uuid.UUID, typ string, ttl time.Duration) Claims {
	now := m.now().UTC()
	return Claims{
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   userID.String(),
			Issuer:    m.issuer,
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(ttl)),
			ID:        uuid.NewString(),
		},
		Typ: typ,
	}
}

func (m *Manager) sign(claims Claims) (string, error) {
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
	signed, err := token.SignedString(m.secret)
	if err != nil {
		return "", fmt.Errorf("sign token: %w", err)
	}
	return signed, nil
}
