package handler

import "testing"

func TestCleanCollectionUploadPathUsesSubmittedRelativePath(t *testing.T) {
	got, ok := cleanCollectionUploadPath("a.txt", "folder/sub/a.txt")
	if !ok {
		t.Fatal("expected path to be valid")
	}
	if got != "folder/sub/a.txt" {
		t.Fatalf("expected folder/sub/a.txt, got %q", got)
	}
}

func TestCleanCollectionUploadPathFallsBackToFilename(t *testing.T) {
	got, ok := cleanCollectionUploadPath("a.txt", "")
	if !ok {
		t.Fatal("expected filename to be valid")
	}
	if got != "a.txt" {
		t.Fatalf("expected a.txt, got %q", got)
	}
}

func TestCleanCollectionUploadPathRejectsUnsafePaths(t *testing.T) {
	tests := []string{
		"../a.txt",
		"folder/../a.txt",
		"/folder/a.txt",
		"folder//a.txt",
		"folder/./a.txt",
	}

	for _, tt := range tests {
		if got, ok := cleanCollectionUploadPath("fallback.txt", tt); ok {
			t.Fatalf("expected %q to be invalid, got %q", tt, got)
		}
	}

	if got, ok := cleanCollectionUploadPath("", ""); ok {
		t.Fatalf("expected empty path to be invalid, got %q", got)
	}
}
