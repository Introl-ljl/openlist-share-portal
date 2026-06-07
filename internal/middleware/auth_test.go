package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestNewSessionAuthRejectsMissingAndExpiredSessions(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(NewSessionAuth(func(token string) (interface{}, bool) {
		return nil, false
	}))
	r.GET("/protected", func(c *gin.Context) {
		c.Status(http.StatusOK)
	})

	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/protected", nil))
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("missing cookie status = %d", w.Code)
	}

	req := httptest.NewRequest(http.MethodGet, "/protected", nil)
	req.AddCookie(&http.Cookie{Name: "session", Value: "expired"})
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("expired session status = %d", w.Code)
	}
}

func TestNewSessionAuthAcceptsValidSession(t *testing.T) {
	gin.SetMode(gin.TestMode)
	sessionValue := struct{ Username string }{Username: "admin"}
	r := gin.New()
	r.Use(NewSessionAuth(func(token string) (interface{}, bool) {
		if token != "valid" {
			return nil, false
		}
		return &sessionValue, true
	}))
	r.GET("/protected", func(c *gin.Context) {
		got, exists := c.Get("session")
		if !exists || got != &sessionValue {
			t.Fatalf("session not stored in context: %#v", got)
		}
		c.Status(http.StatusNoContent)
	})

	req := httptest.NewRequest(http.MethodGet, "/protected", nil)
	req.AddCookie(&http.Cookie{Name: "session", Value: "valid"})
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusNoContent {
		t.Fatalf("valid session status = %d", w.Code)
	}
}
