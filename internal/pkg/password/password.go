// Package password hashes and verifies passwords with bcrypt.
package password

import (
	"errors"
	"fmt"

	"golang.org/x/crypto/bcrypt"
)

// Hash returns a bcrypt hash. cost is clamped by bcrypt's own limits.
func Hash(plain string, cost int) (string, error) {
	if plain == "" {
		return "", errors.New("password is empty")
	}
	hashed, err := bcrypt.GenerateFromPassword([]byte(plain), cost)
	if err != nil {
		return "", fmt.Errorf("hash password: %w", err)
	}
	return string(hashed), nil
}

func Compare(hash, plain string) error {
	if err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(plain)); err != nil {
		return errors.New("password does not match")
	}
	return nil
}

type Hasher struct {
	Cost int
}

func (h Hasher) Hash(plain string) (string, error) {
	return Hash(plain, h.Cost)
}

func (h Hasher) Compare(hash, plain string) error {
	return Compare(hash, plain)
}
