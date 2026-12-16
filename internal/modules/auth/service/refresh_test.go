package service

import (
	"testing"
	"time"
)

func TestClassifyRefresh(t *testing.T) {
	now := time.Now()
	if got := classifyRefresh(false, false, now.Add(time.Minute), now); got != refreshValid {
		t.Fatalf("valid = %d", got)
	}
	if got := classifyRefresh(true, false, now.Add(time.Minute), now); got != refreshReuse {
		t.Fatalf("revoked = %d", got)
	}
	if got := classifyRefresh(false, true, now.Add(time.Minute), now); got != refreshReuse {
		t.Fatalf("replaced = %d", got)
	}
	if got := classifyRefresh(false, false, now.Add(-time.Second), now); got != refreshExpired {
		t.Fatalf("expired = %d", got)
	}
}

func TestRefreshSecretHashIsStable(t *testing.T) {
	raw, hash, err := newRefreshSecret()
	if err != nil {
		t.Fatal(err)
	}
	if raw == "" || hash == "" || raw == hash {
		t.Fatalf("raw and hash were not distinct")
	}
	if hashRefresh(raw) != hash {
		t.Fatal("hash did not match the stored form")
	}
}
