package service

import (
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"time"
)

type refreshClass int

const (
	refreshValid refreshClass = iota
	refreshExpired
	refreshReuse
)

func classifyRefresh(revoked, replaced bool, expiresAt, now time.Time) refreshClass {
	if revoked || replaced {
		return refreshReuse
	}
	if !expiresAt.After(now) {
		return refreshExpired
	}
	return refreshValid
}

func newRefreshSecret() (raw, hash string, err error) {
	buf := make([]byte, 32)
	if _, err = rand.Read(buf); err != nil {
		return "", "", err
	}
	raw = hex.EncodeToString(buf)
	sum := sha256.Sum256([]byte(raw))
	return raw, hex.EncodeToString(sum[:]), nil
}

func hashRefresh(raw string) string {
	sum := sha256.Sum256([]byte(raw))
	return hex.EncodeToString(sum[:])
}
