package handler

import (
	"crypto/sha256"
	"encoding/hex"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/introl/openlist-ext-web/internal/session"
)

func setSessionCookie(c *gin.Context, token string, maxAge int) {
	http.SetCookie(c.Writer, &http.Cookie{
		Name:     "session",
		Value:    token,
		MaxAge:   maxAge,
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteStrictMode,
	})
}

func clearSessionCookie(c *gin.Context) {
	http.SetCookie(c.Writer, &http.Cookie{
		Name:     "session",
		Value:    "",
		MaxAge:   -1,
		Path:     "/",
		HttpOnly: true,
		SameSite: http.SameSiteStrictMode,
	})
}

type loginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

func (h *Handler) Login(c *gin.Context) {
	var req loginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "username and password required"})
		return
	}

	passwordHash := sha256Hex(req.Password)

	jwt, err := h.OLClient.LoginHash(req.Username, passwordHash)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"code": 401, "message": err.Error()})
		return
	}

	h.OLClient.SetCredentials(req.Username, passwordHash)
	h.OLClient.EnsureRefresher(h.Cfg.JWTRefreshInterval)

	sess := h.SessionMgr.Create(jwt, req.Username)

	setSessionCookie(c, sess.Token, int(h.Cfg.SessionMaxAge.Seconds()))

	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "success", "data": gin.H{
		"logged_in": true,
		"username":  req.Username,
	}})
}

func (h *Handler) Logout(c *gin.Context) {
	token, err := c.Cookie("session")
	if err == nil && token != "" {
		h.SessionMgr.Delete(token)
	}
	clearSessionCookie(c)
	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "success"})
}

func (h *Handler) Me(c *gin.Context) {
	s, _ := c.Get("session")
	sess, ok := s.(*session.Session)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"code": 401, "message": "unauthorized"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "success", "data": gin.H{
		"logged_in": true,
		"username":  sess.Username,
	}})
}

func sha256Hex(s string) string {
	h := sha256.Sum256([]byte(s + "-https://github.com/alist-org/alist"))
	return hex.EncodeToString(h[:])
}
