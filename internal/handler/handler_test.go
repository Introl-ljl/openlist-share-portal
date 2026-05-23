package handler

import (
	"encoding/json"
	"testing"
)

func TestValidatePathScopeRootSelectedItems(t *testing.T) {
	selected := []string{"allowed.txt", "allowed-dir"}

	if !validatePathScope("/", selected, "/") {
		t.Fatal("expected root listing to be allowed")
	}
	if !validatePathScope("/", selected, "/allowed.txt") {
		t.Fatal("expected selected root file to be allowed")
	}
	if !validatePathScope("/", selected, "/allowed-dir/nested.txt") {
		t.Fatal("expected path below selected root directory to be allowed")
	}
	if validatePathScope("/", selected, "/blocked.txt") {
		t.Fatal("expected unselected root file to be denied")
	}
	if validatePathScope("/", selected, "/blocked-dir/nested.txt") {
		t.Fatal("expected path below unselected root directory to be denied")
	}
}

func TestValidatePathScopeNestedSelectedItems(t *testing.T) {
	selected := []string{"allowed"}

	if !validatePathScope("/scope", selected, "/scope") {
		t.Fatal("expected scope listing to be allowed")
	}
	if !validatePathScope("/scope", selected, "/scope/allowed/file.txt") {
		t.Fatal("expected path below selected item to be allowed")
	}
	if validatePathScope("/scope", selected, "/scope/blocked/file.txt") {
		t.Fatal("expected path below unselected item to be denied")
	}
	if validatePathScope("/scope", selected, "/other/allowed/file.txt") {
		t.Fatal("expected path outside scope to be denied")
	}
}

func TestOptionalTimeTracksFieldPresence(t *testing.T) {
	var absent updateShareRequest
	if err := json.Unmarshal([]byte(`{"path":"/docs"}`), &absent); err != nil {
		t.Fatal(err)
	}
	if absent.ExpiresAt.Set {
		t.Fatal("expected missing expires_at to remain unset")
	}

	var cleared updateShareRequest
	if err := json.Unmarshal([]byte(`{"expires_at":null}`), &cleared); err != nil {
		t.Fatal(err)
	}
	if !cleared.ExpiresAt.Set || cleared.ExpiresAt.Value != nil {
		t.Fatal("expected explicit null expires_at to be tracked")
	}

	var provided updateShareRequest
	if err := json.Unmarshal([]byte(`{"expires_at":"2026-05-23T12:00:00Z"}`), &provided); err != nil {
		t.Fatal(err)
	}
	if !provided.ExpiresAt.Set || provided.ExpiresAt.Value == nil {
		t.Fatal("expected provided expires_at to be parsed")
	}
}
