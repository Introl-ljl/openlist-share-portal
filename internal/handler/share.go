package handler

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/introl/openlist-ext-web/internal/model"
	"golang.org/x/crypto/bcrypt"
)

// GetShare handles GET /api/share/:code — returns share metadata.
func (h *Handler) GetShare(c *gin.Context) {
	code := c.Param("code")
	var share model.ShareLink
	if err := h.DB.Where("code = ?", code).First(&share).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"code": 404, "message": "share not found"})
		return
	}

	hasPassword := share.PasswordHash != ""
	expired := share.ExpiresAt != nil && share.ExpiresAt.Before(time.Now())

	resp := gin.H{
		"path":        share.Path,
		"has_password": hasPassword,
		"enabled":     share.Enabled && !expired,
		"expired":     expired,
	}

	if !hasPassword && share.Enabled && !expired {
		token := h.TempTokenMgr.Create(share.Code, share.Path, 15*time.Minute)
		resp["token"] = token
	}

	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "success", "data": resp})
}

type verifyRequest struct {
	Password string `json:"password" binding:"required"`
}

// VerifyShare handles POST /api/share/:code/verify — verifies share password.
func (h *Handler) VerifyShare(c *gin.Context) {
	code := c.Param("code")
	var share model.ShareLink
	if err := h.DB.Where("code = ?", code).First(&share).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"code": 404, "message": "share not found"})
		return
	}

	if !share.Enabled {
		c.JSON(http.StatusForbidden, gin.H{"code": 403, "message": "share is disabled"})
		return
	}

	if share.ExpiresAt != nil && share.ExpiresAt.Before(time.Now()) {
		c.JSON(http.StatusGone, gin.H{"code": 410, "message": "share has expired"})
		return
	}

	var req verifyRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "password required"})
		return
	}

	if err := bcrypt.CompareHashAndPassword([]byte(share.PasswordHash), []byte(req.Password)); err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"code": 401, "message": "incorrect password"})
		return
	}

	token := h.TempTokenMgr.Create(share.Code, share.Path, 15*time.Minute)
	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "success", "data": gin.H{"token": token}})
}

// ListShareFiles handles GET /api/share/:code/files?token=...&path=...
func (h *Handler) ListShareFiles(c *gin.Context) {
	code := c.Param("code")
	reqPath := c.Query("path")
	tokenStr := c.Query("token")

	if reqPath == "" {
		reqPath = "/"
	}

	var share model.ShareLink
	if err := h.DB.Where("code = ?", code).First(&share).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"code": 404, "message": "share not found"})
		return
	}

	if !share.Enabled {
		c.JSON(http.StatusForbidden, gin.H{"code": 403, "message": "share is disabled"})
		return
	}

	if share.ExpiresAt != nil && share.ExpiresAt.Before(time.Now()) {
		c.JSON(http.StatusGone, gin.H{"code": 410, "message": "share has expired"})
		return
	}

	claims, ok := h.TempTokenMgr.Verify(tokenStr)
	if !ok || claims.ShareCode != code {
		c.JSON(http.StatusForbidden, gin.H{"code": 403, "message": "invalid or expired token"})
		return
	}

	if !validatePathScope(claims.ScopePath, reqPath) {
		c.JSON(http.StatusForbidden, gin.H{"code": 403, "message": "access denied"})
		return
	}

	data, err := h.OLClient.ListFiles(reqPath, "", 0, 0)
	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"code": 502, "message": "failed to list files"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "success", "data": data})
}

// GetShareFile handles GET /api/share/:code/file?token=...&path=...
func (h *Handler) GetShareFile(c *gin.Context) {
	code := c.Param("code")
	reqPath := c.Query("path")
	tokenStr := c.Query("token")

	if reqPath == "" {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "path required"})
		return
	}

	var share model.ShareLink
	if err := h.DB.Where("code = ?", code).First(&share).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"code": 404, "message": "share not found"})
		return
	}

	if !share.Enabled {
		c.JSON(http.StatusForbidden, gin.H{"code": 403, "message": "share is disabled"})
		return
	}

	if share.ExpiresAt != nil && share.ExpiresAt.Before(time.Now()) {
		c.JSON(http.StatusGone, gin.H{"code": 410, "message": "share has expired"})
		return
	}

	claims, ok := h.TempTokenMgr.Verify(tokenStr)
	if !ok || claims.ShareCode != code {
		c.JSON(http.StatusForbidden, gin.H{"code": 403, "message": "invalid or expired token"})
		return
	}

	if !validatePathScope(claims.ScopePath, reqPath) {
		c.JSON(http.StatusForbidden, gin.H{"code": 403, "message": "access denied"})
		return
	}

	data, err := h.OLClient.GetFile(reqPath)
	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"code": 502, "message": "failed to get file info"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "success", "data": data})
}
