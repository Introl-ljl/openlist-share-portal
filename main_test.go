package main

import "testing"

func TestDetectContentType(t *testing.T) {
	tests := map[string]string{
		"index.html":     "text/html; charset=utf-8",
		"styles.css":     "text/css; charset=utf-8",
		"app.js":         "application/javascript; charset=utf-8",
		"manifest.json":  "application/json",
		"logo.svg":       "image/svg+xml",
		"image.png":      "image/png",
		"favicon.ico":    "image/x-icon",
		"font.woff2":     "font/woff2",
		"font.woff":      "font/woff",
		"download.bin":   "text/plain; charset=utf-8",
		"nested/app.css": "text/css; charset=utf-8",
	}

	for name, want := range tests {
		if got := detectContentType(name); got != want {
			t.Fatalf("detectContentType(%q) = %q, want %q", name, got, want)
		}
	}
}
