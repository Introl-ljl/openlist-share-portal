package session

import (
	"encoding/hex"
	"testing"
	"time"
)

func TestManagerCreateGetDelete(t *testing.T) {
	m := NewManager(time.Hour)
	defer m.Stop()

	s := m.Create("jwt-token", "admin")
	if s.Token == "" {
		t.Fatal("expected token")
	}
	if _, err := hex.DecodeString(s.Token); err != nil {
		t.Fatalf("expected hex token: %v", err)
	}
	if len(s.Token) != 64 {
		t.Fatalf("expected 32-byte token encoded as 64 hex chars, got %d", len(s.Token))
	}

	got, ok := m.Get(s.Token)
	if !ok {
		t.Fatal("expected session to be found")
	}
	if got.JWT != "jwt-token" || got.Username != "admin" {
		t.Fatalf("unexpected session: %+v", got)
	}

	m.Delete(s.Token)
	if _, ok := m.Get(s.Token); ok {
		t.Fatal("expected deleted session to be gone")
	}
}

func TestManagerExpiresSessionOnAccess(t *testing.T) {
	m := NewManager(time.Millisecond)
	defer m.Stop()

	s := m.Create("jwt-token", "admin")
	s.LastAccess = time.Now().Add(-time.Hour)

	if _, ok := m.Get(s.Token); ok {
		t.Fatal("expected expired session to be removed")
	}
	if _, ok := m.Get(s.Token); ok {
		t.Fatal("expected expired session to stay removed")
	}
}
