package password

import (
	"testing"

	"golang.org/x/crypto/bcrypt"
)

func TestHashAndCompare(t *testing.T) {
	hash, err := Hash("Password123!", bcrypt.MinCost)
	if err != nil {
		t.Fatal(err)
	}
	if err := Compare(hash, "Password123!"); err != nil {
		t.Fatal(err)
	}
	if err := Compare(hash, "wrong-password"); err == nil {
		t.Fatal("expected mismatch")
	}
}

func TestHashRejectsEmpty(t *testing.T) {
	if _, err := Hash("", bcrypt.MinCost); err == nil {
		t.Fatal("expected error")
	}
}
