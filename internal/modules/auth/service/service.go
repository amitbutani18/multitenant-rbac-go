// Package service implements login, tenant selection, refresh rotation, and logout.
package service

import (
	"context"
	"strings"
	"time"

	"github.com/google/uuid"

	auditmodel "go-multitenant-rbac/internal/modules/audit/model"
	authmodel "go-multitenant-rbac/internal/modules/auth/model"
	usermodel "go-multitenant-rbac/internal/modules/user/model"
	apperrors "go-multitenant-rbac/internal/pkg/errors"
	"go-multitenant-rbac/internal/pkg/jwt"
	"go-multitenant-rbac/internal/platform/authctx"
	"go-multitenant-rbac/internal/platform/requestmeta"
	"go-multitenant-rbac/internal/platform/uow"
)

type Passwords interface {
	Hash(password string) (string, error)
	Compare(hash, plain string) error
}

// Denylist records revoked access-token identifiers. Failures fail closed.
type Denylist interface {
	RevokeJTI(ctx context.Context, jti string, ttl time.Duration) error
	JTIRevoked(ctx context.Context, jti string) (bool, error)
}

type Service struct {
	tx        uow.Transactor
	tokens    *jwt.Manager
	passwords Passwords
	denylist  Denylist
	now       func() time.Time
}

func New(tx uow.Transactor, tokens *jwt.Manager, passwords Passwords, denylist Denylist) *Service {
	return &Service{tx: tx, tokens: tokens, passwords: passwords, denylist: denylist, now: time.Now}
}

// Register creates a global identity with no tenant membership.
func (s *Service) Register(ctx context.Context, name, email, password string, meta requestmeta.Meta) (usermodel.User, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	hash, err := s.passwords.Hash(password)
	if err != nil {
		return usermodel.User{}, err
	}
	var user usermodel.User
	err = s.tx.WithinIdentity(ctx, func(unit uow.Unit) error {
		created, err := unit.Users.Create(ctx, strings.TrimSpace(name), email, hash)
		if err != nil {
			return err
		}
		user = created
		return unit.Audit.Write(ctx, auditmodel.Event{
			Action: auditmodel.ActionUserCreate, TargetType: "user", TargetID: &user.ID,
			Metadata: map[string]string{"email": user.Email}, IPAddress: meta.IP, UserAgent: meta.UserAgent,
		})
	})
	user.PasswordHash = ""
	return user, err
}

// Login verifies a password and issues a platform token, a tenant session, or a tenant-selection token.
func (s *Service) Login(ctx context.Context, email, password string, meta requestmeta.Meta) (authmodel.Session, error) {
	email = strings.ToLower(strings.TrimSpace(email))
	user, memberships, authErr := s.authenticate(ctx, email, password)
	if authErr != nil {
		if apperrors.IsCode(authErr, apperrors.CodeUnauthorized) {
			s.recordFailure(ctx, email, user.ID, meta)
		}
		return authmodel.Session{}, authErr
	}
	session := authmodel.Session{TokenType: "Bearer", Memberships: memberships}
	err := s.tx.WithinIdentity(ctx, func(unit uow.Unit) error {
		if user.IsPlatformAdmin {
			raw, _, err := s.tokens.IssuePlatform(user.ID)
			if err != nil {
				return err
			}
			session.PlatformToken = raw
		}
		switch len(memberships) {
		case 0:
			if session.PlatformToken == "" {
				return apperrors.Forbidden("no active tenant membership")
			}
		case 1:
			access, refresh, err := s.issuePair(ctx, unit, user.ID, memberships[0], meta)
			if err != nil {
				return err
			}
			session.AccessToken = access
			session.RefreshToken = refresh
			session.ExpiresIn = int64(s.tokens.AccessTTL().Seconds())
		default:
			raw, _, err := s.tokens.IssueSelection(user.ID)
			if err != nil {
				return err
			}
			session.SelectionToken = raw
			session.ExpiresIn = int64(s.tokens.AccessTTL().Seconds())
		}
		event := auditmodel.Event{
			ActorUserID: &user.ID, Action: auditmodel.ActionLoginSuccess, TargetType: "user", TargetID: &user.ID,
			IPAddress: meta.IP, UserAgent: meta.UserAgent,
		}
		if len(memberships) == 1 {
			event.TenantID = &memberships[0].TenantID
		}
		return unit.Audit.Write(ctx, event)
	})
	return session, err
}

func (s *Service) SelectTenant(ctx context.Context, userID, tenantID uuid.UUID, meta requestmeta.Meta) (authmodel.Session, error) {
	var session authmodel.Session
	err := s.tx.WithinIdentity(ctx, func(unit uow.Unit) error {
		memberships, err := unit.Auth.ListActiveMemberships(ctx, userID)
		if err != nil {
			return err
		}
		var chosen *authmodel.Membership
		for i := range memberships {
			if memberships[i].TenantID == tenantID {
				chosen = &memberships[i]
				break
			}
		}
		if chosen == nil {
			return apperrors.Forbidden("tenant is not available")
		}
		access, refresh, err := s.issuePair(ctx, unit, userID, *chosen, meta)
		if err != nil {
			return err
		}
		session = authmodel.Session{
			AccessToken: access, RefreshToken: refresh, ExpiresIn: int64(s.tokens.AccessTTL().Seconds()),
			TokenType: "Bearer", Memberships: []authmodel.Membership{*chosen},
		}
		return unit.Audit.Write(ctx, auditmodel.Event{
			TenantID: &tenantID, ActorUserID: &userID, Action: auditmodel.ActionLoginSuccess,
			TargetType: "tenant", TargetID: &tenantID, IPAddress: meta.IP, UserAgent: meta.UserAgent,
		})
	})
	return session, err
}

// Refresh rotates a refresh token and detects reuse of a revoked token.
func (s *Service) Refresh(ctx context.Context, raw string, meta requestmeta.Meta) (authmodel.Session, error) {
	var (
		session authmodel.Session
		reuse   bool
	)
	err := s.tx.WithinIdentity(ctx, func(unit uow.Unit) error {
		token, err := unit.Auth.GetRefreshByHash(ctx, hashRefresh(raw))
		if apperrors.IsCode(err, apperrors.CodeNotFound) {
			return apperrors.Unauthorized("invalid refresh token")
		}
		if err != nil {
			return err
		}
		switch classifyRefresh(token.Revoked, token.Replaced, token.ExpiresAt, s.now()) {
		case refreshReuse:
			if err := unit.Auth.RevokeFamily(ctx, token.FamilyID); err != nil {
				return err
			}
			if err := unit.Audit.Write(ctx, auditmodel.Event{
				TenantID: &token.TenantID, ActorUserID: &token.UserID, Action: auditmodel.ActionRefreshReuse,
				TargetType: "refresh_token", TargetID: &token.ID, IPAddress: meta.IP, UserAgent: meta.UserAgent,
			}); err != nil {
				return err
			}
			reuse = true
			return nil
		case refreshExpired:
			return apperrors.Unauthorized("invalid refresh token")
		}
		state, err := unit.Auth.GetAccessContext(ctx, token.MembershipID, token.TenantID, token.UserID)
		if apperrors.IsCode(err, apperrors.CodeNotFound) {
			return apperrors.Unauthorized("invalid refresh token")
		}
		if err != nil {
			return err
		}
		if err := sessionState(state); err != nil {
			return err
		}
		secret, hash, err := newRefreshSecret()
		if err != nil {
			return err
		}
		inserted, err := unit.Auth.InsertRefresh(ctx, token.UserID, token.TenantID, token.MembershipID, token.FamilyID, hash, s.now().Add(s.tokens.RefreshTTL()), meta.UserAgent, meta.IP)
		if err != nil {
			return err
		}
		if err := unit.Auth.RevokeRefresh(ctx, token.ID, &inserted.ID); err != nil {
			return err
		}
		access, _, err := s.tokens.IssueAccess(token.UserID, token.TenantID, token.MembershipID)
		if err != nil {
			return err
		}
		session = authmodel.Session{
			AccessToken: access, RefreshToken: secret, ExpiresIn: int64(s.tokens.AccessTTL().Seconds()), TokenType: "Bearer",
		}
		return nil
	})
	if err != nil {
		return authmodel.Session{}, err
	}
	if reuse {
		return authmodel.Session{}, apperrors.Unauthorized("invalid refresh token")
	}
	return session, nil
}

func (s *Service) Logout(ctx context.Context, principal authctx.Principal, rawRefresh string, meta requestmeta.Meta) error {
	if err := s.denylist.RevokeJTI(ctx, principal.JTI, time.Until(principal.ExpiresAt)); err != nil {
		return apperrors.Unavailable("token revocation unavailable", err)
	}
	return s.tx.WithinIdentity(ctx, func(unit uow.Unit) error {
		token, err := unit.Auth.GetRefreshByHash(ctx, hashRefresh(rawRefresh))
		if apperrors.IsCode(err, apperrors.CodeNotFound) || (err == nil && token.UserID != principal.UserID) {
			return apperrors.Unauthorized("invalid refresh token")
		}
		if err != nil {
			return err
		}
		if err := unit.Auth.RevokeFamily(ctx, token.FamilyID); err != nil {
			return err
		}
		return unit.Audit.Write(ctx, auditmodel.Event{
			TenantID: &token.TenantID, ActorUserID: &principal.UserID, Action: auditmodel.ActionLogout,
			TargetType: "user", TargetID: &principal.UserID, IPAddress: meta.IP, UserAgent: meta.UserAgent,
		})
	})
}

// ValidateAccess checks that the token's tenant and membership are still active.
func (s *Service) ValidateAccess(ctx context.Context, claims jwt.Claims) (authctx.Principal, error) {
	userID, tenantID, membershipID, err := parseAccess(claims)
	if err != nil {
		return authctx.Principal{}, apperrors.Unauthorized("invalid token")
	}
	var state authmodel.AccessContext
	err = s.tx.WithinTenant(ctx, tenantID, func(unit uow.Unit) error {
		var err error
		state, err = unit.Auth.GetAccessContext(ctx, membershipID, tenantID, userID)
		return err
	})
	if apperrors.IsCode(err, apperrors.CodeNotFound) {
		return authctx.Principal{}, apperrors.Unauthorized("invalid token")
	}
	if err != nil {
		return authctx.Principal{}, err
	}
	if err := sessionState(state); err != nil {
		return authctx.Principal{}, err
	}
	return principalFrom(claims, userID, tenantID, membershipID), nil
}

// ValidateSelection checks that a tenant-selection token still belongs to an active user.
func (s *Service) ValidateSelection(ctx context.Context, claims jwt.Claims) (authctx.Principal, error) {
	userID, err := uuid.Parse(claims.Subject)
	if err != nil {
		return authctx.Principal{}, apperrors.Unauthorized("invalid token")
	}
	var user usermodel.User
	err = s.tx.WithinIdentity(ctx, func(unit uow.Unit) error {
		var err error
		user, err = unit.Users.GetByID(ctx, userID)
		return err
	})
	if apperrors.IsCode(err, apperrors.CodeNotFound) || (err == nil && (user.DeletedAt != nil || user.Status != usermodel.StatusActive)) {
		return authctx.Principal{}, apperrors.Unauthorized("invalid token")
	}
	if err != nil {
		return authctx.Principal{}, err
	}
	return principalFrom(claims, userID, uuid.Nil, uuid.Nil), nil
}

// ValidatePlatform checks that the token subject is still a platform administrator.
func (s *Service) ValidatePlatform(ctx context.Context, claims jwt.Claims) (authctx.Principal, error) {
	userID, err := uuid.Parse(claims.Subject)
	if err != nil {
		return authctx.Principal{}, apperrors.Unauthorized("invalid token")
	}
	var user usermodel.User
	err = s.tx.WithinPlatform(ctx, func(unit uow.Unit) error {
		var err error
		user, err = unit.Users.GetByID(ctx, userID)
		return err
	})
	if apperrors.IsCode(err, apperrors.CodeNotFound) || (err == nil && !user.IsPlatformAdmin) {
		return authctx.Principal{}, apperrors.Forbidden("platform access required")
	}
	if err != nil {
		return authctx.Principal{}, err
	}
	if user.DeletedAt != nil || user.Status != usermodel.StatusActive {
		return authctx.Principal{}, apperrors.Unauthorized("invalid token")
	}
	return principalFrom(claims, userID, uuid.Nil, uuid.Nil), nil
}

// CheckDenylist fails closed when revocation state cannot be read.
func (s *Service) CheckDenylist(ctx context.Context, jti string) error {
	revoked, err := s.denylist.JTIRevoked(ctx, jti)
	if err != nil {
		return apperrors.Unavailable("token revocation unavailable", err)
	}
	if revoked {
		return apperrors.Unauthorized("invalid token")
	}
	return nil
}

func (s *Service) authenticate(ctx context.Context, email, password string) (usermodel.User, []authmodel.Membership, error) {
	var (
		user        usermodel.User
		memberships []authmodel.Membership
	)
	err := s.tx.WithinIdentity(ctx, func(unit uow.Unit) error {
		found, err := unit.Users.GetByEmail(ctx, email)
		if apperrors.IsCode(err, apperrors.CodeNotFound) {
			return apperrors.Unauthorized("invalid email or password")
		}
		if err != nil {
			return err
		}
		user = found
		if found.DeletedAt != nil || found.Status != usermodel.StatusActive || s.passwords.Compare(found.PasswordHash, password) != nil {
			return apperrors.Unauthorized("invalid email or password")
		}
		memberships, err = unit.Auth.ListActiveMemberships(ctx, found.ID)
		return err
	})
	user.PasswordHash = ""
	return user, memberships, err
}

func (s *Service) recordFailure(ctx context.Context, email string, userID uuid.UUID, meta requestmeta.Meta) {
	_ = s.tx.WithinIdentity(ctx, func(unit uow.Unit) error {
		var actor *uuid.UUID
		if userID != uuid.Nil {
			actor = &userID
		}
		return unit.Audit.Write(ctx, auditmodel.Event{
			ActorUserID: actor, Action: auditmodel.ActionLoginFailure, TargetType: "user", TargetID: actor,
			Metadata: map[string]string{"email": email}, IPAddress: meta.IP, UserAgent: meta.UserAgent,
		})
	})
}

func (s *Service) issuePair(ctx context.Context, unit uow.Unit, userID uuid.UUID, membership authmodel.Membership, meta requestmeta.Meta) (string, string, error) {
	secret, hash, err := newRefreshSecret()
	if err != nil {
		return "", "", err
	}
	if _, err := unit.Auth.InsertRefresh(ctx, userID, membership.TenantID, membership.MembershipID, uuid.New(), hash, s.now().Add(s.tokens.RefreshTTL()), meta.UserAgent, meta.IP); err != nil {
		return "", "", err
	}
	access, _, err := s.tokens.IssueAccess(userID, membership.TenantID, membership.MembershipID)
	if err != nil {
		return "", "", err
	}
	return access, secret, nil
}

func sessionState(state authmodel.AccessContext) error {
	if state.UserGone || state.MembershipGone || state.TenantGone || state.UserStatus != usermodel.StatusActive {
		return apperrors.Unauthorized("invalid token")
	}
	if state.TenantStatus != "active" || state.MembershipStatus != "active" {
		return apperrors.Forbidden("tenant access is suspended")
	}
	return nil
}

func parseAccess(claims jwt.Claims) (uuid.UUID, uuid.UUID, uuid.UUID, error) {
	userID, err := uuid.Parse(claims.Subject)
	if err != nil {
		return uuid.Nil, uuid.Nil, uuid.Nil, err
	}
	tenantID, err := uuid.Parse(claims.TenantID)
	if err != nil {
		return uuid.Nil, uuid.Nil, uuid.Nil, err
	}
	membershipID, err := uuid.Parse(claims.MembershipID)
	if err != nil {
		return uuid.Nil, uuid.Nil, uuid.Nil, err
	}
	return userID, tenantID, membershipID, nil
}

func principalFrom(claims jwt.Claims, userID, tenantID, membershipID uuid.UUID) authctx.Principal {
	expires := time.Time{}
	if claims.ExpiresAt != nil {
		expires = claims.ExpiresAt.Time
	}
	return authctx.Principal{
		UserID: userID, TenantID: tenantID, MembershipID: membershipID,
		JTI: claims.ID, ExpiresAt: expires, Type: claims.Typ,
	}
}
