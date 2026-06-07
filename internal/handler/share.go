package handler

import (
	"net/http"
	"path"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/introl/openlist-ext-web/internal/model"
	"github.com/introl/openlist-ext-web/internal/openlist"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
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

	// Auto-disable if expired
	if expired && share.Enabled {
		share.Enabled = false
		h.DB.Model(&share).Update("enabled", false)
	}

	resp := gin.H{
		"path":            share.Path,
		"selected_items":  share.SelectedItems,
		"has_password":    hasPassword,
		"enabled":         share.Enabled,
		"expired":         expired,
		"visit_count":     share.VisitCount,
		"max_visit_count": share.MaxVisitCount,
	}

	if !hasPassword && share.Enabled && !expired {
		allowed, err := h.consumeShareVisit(&share)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": "failed to record visit"})
			return
		}
		resp["visit_count"] = share.VisitCount
		if !allowed {
			resp["enabled"] = false
		} else {
			token := h.TempTokenMgr.Create(share.Code, share.Path, share.SelectedItems, 15*time.Minute)
			resp["token"] = token
		}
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
		h.DB.Model(&share).Update("enabled", false)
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

	allowed, err := h.consumeShareVisit(&share)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": "failed to record visit"})
		return
	}
	if !allowed {
		c.JSON(http.StatusForbidden, gin.H{"code": 403, "message": "share is disabled"})
		return
	}

	token := h.TempTokenMgr.Create(share.Code, share.Path, share.SelectedItems, 15*time.Minute)
	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "success", "data": gin.H{"token": token}})
}

func (h *Handler) consumeShareVisit(share *model.ShareLink) (bool, error) {
	result := h.DB.Model(&model.ShareLink{}).
		Where("id = ? AND (max_visit_count IS NULL OR visit_count < max_visit_count)", share.ID).
		UpdateColumn("visit_count", gorm.Expr("visit_count + 1"))
	if result.Error != nil {
		return false, result.Error
	}

	if err := h.DB.First(share, share.ID).Error; err != nil {
		return false, err
	}

	return result.RowsAffected > 0, nil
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
		h.DB.Model(&share).Update("enabled", false)
		c.JSON(http.StatusGone, gin.H{"code": 410, "message": "share has expired"})
		return
	}

	claims, ok := h.TempTokenMgr.Verify(tokenStr)
	if !ok || claims.ShareCode != code {
		c.JSON(http.StatusForbidden, gin.H{"code": 403, "message": "invalid or expired token"})
		return
	}

	if !validatePathScope(claims.ScopePath, claims.SelectedItems, reqPath) {
		c.JSON(http.StatusForbidden, gin.H{"code": 403, "message": "access denied"})
		return
	}

	data, err := h.OLClient.ListFiles(reqPath, "", 0, 0)
	if err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"code": 502, "message": "failed to list files"})
		return
	}

	// Filter by selected_items at the virtual root level
	if len(claims.SelectedItems) > 0 && path.Clean("/"+reqPath) == path.Clean("/"+claims.ScopePath) {
		selectedSet := make(map[string]bool, len(claims.SelectedItems))
		for _, item := range claims.SelectedItems {
			selectedSet[item] = true
		}
		filtered := make([]openlist.FileItem, 0, len(data.Content))
		for _, item := range data.Content {
			if selectedSet[item.Name] {
				filtered = append(filtered, item)
			}
		}
		data.Content = filtered
		data.Total = len(filtered)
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
		h.DB.Model(&share).Update("enabled", false)
		c.JSON(http.StatusGone, gin.H{"code": 410, "message": "share has expired"})
		return
	}

	claims, ok := h.TempTokenMgr.Verify(tokenStr)
	if !ok || claims.ShareCode != code {
		c.JSON(http.StatusForbidden, gin.H{"code": 403, "message": "invalid or expired token"})
		return
	}

	if !validatePathScope(claims.ScopePath, claims.SelectedItems, reqPath) {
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
