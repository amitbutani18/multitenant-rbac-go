package jwt

import (
	"testing"
	"time"

	lib "github.com/golang-jwt/jwt/v5"

	"github.com/google/uuid"
)

func TestIssueAndParseAccess(t *testing.T) {
	manager := testManager()
	userID := uuid.New()
	tenantID := uuid.New()
	membershipID := uuid.New()

	raw, claims, err := manager.IssueAccess(userID, tenantID, membershipID)
	if err != nil {
		t.Fatal(err)
	}
	if claims.Typ != TypeAccess || claims.TenantID != tenantID.String() || claims.MembershipID != membershipID.String() {
		t.Fatalf("claims = %+v", claims)
	}

	parsed, err := manager.Parse(raw, TypeAccess)
	if err != nil {
		t.Fatal(err)
	}
	if parsed.Subject != userID.String() || parsed.ID == "" || parsed.Issuer != "go-multitenant-rbac" {
		t.Fatalf("parsed = %+v", parsed)
	}
}

func TestParseRejectsWrongTypeExpiredAndIssuer(t *testing.T) {
	manager := testManager()
	raw, _, err := manager.IssuePlatform(uuid.New())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := manager.Parse(raw, TypeAccess); err == nil {
		t.Fatal("expected type mismatch")
	}
	if _, err := manager.Parse(raw+"x", TypePlatform); err == nil {
		t.Fatal("expected bad signature")
	}

	expired := testManager()
	expired.now = func() time.Time { return time.Now().Add(-time.Hour) }
	old, _, err := expired.IssueAccess(uuid.New(), uuid.New(), uuid.New())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := manager.Parse(old, TypeAccess); err == nil {
		t.Fatal("expected expired token")
	}

	other := New(Config{Secret: "abcdefghijklmnopqrstuvwxyz012345", Issuer: "other", AccessTTL: time.Minute, RefreshTTL: time.Hour, SelectionTTL: time.Minute})
	foreign, _, err := other.IssueAccess(uuid.New(), uuid.New(), uuid.New())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := manager.Parse(foreign, TypeAccess); err == nil {
		t.Fatal("expected issuer mismatch")
	}
}

func TestParseRejectsNoneAlgorithm(t *testing.T) {
	manager := testManager()
	token := lib.NewWithClaims(lib.SigningMethodNone, Claims{Typ: TypeAccess})
	raw, err := token.SignedString(lib.UnsafeAllowNoneSignatureType)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := manager.Parse(raw, TypeAccess); err == nil {
		t.Fatal("expected alg rejection")
	}
}

func testManager() *Manager {
	return New(Config{
		Secret:       "abcdefghijklmnopqrstuvwxyz012345",
		Issuer:       "go-multitenant-rbac",
		AccessTTL:    15 * time.Minute,
		RefreshTTL:   7 * 24 * time.Hour,
		SelectionTTL: 5 * time.Minute,
	})
}
