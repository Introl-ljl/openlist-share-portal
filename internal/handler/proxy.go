package handler

import (
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/introl/openlist-ext-web/internal/model"
)

// ProxyDownload handles GET /api/proxy/download?share=:code&path=:file_path
// It verifies path scope, fetches raw_url from OpenList, rewrites internal hosts,
// and redirects the browser.
func (h *Handler) ProxyDownload(c *gin.Context) {
	shareCode := c.Query("share")
	filePath := c.Query("path")
	tokenStr := c.Query("token")

	if shareCode == "" || filePath == "" {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "share and path required"})
		return
	}

	var share model.ShareLink
	if err := h.DB.Where("code = ?", shareCode).First(&share).Error; err != nil {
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
	if !ok || claims.ShareCode != shareCode {
		c.JSON(http.StatusForbidden, gin.H{"code": 403, "message": "invalid or expired token"})
		return
	}

	if !validatePathScope(claims.ScopePath, claims.SelectedItems, filePath) {
		c.JSON(http.StatusForbidden, gin.H{"code": 403, "message": "access denied"})
		return
	}

	fileInfo, err := h.OLClient.GetFile(filePath)
	if err != nil {
		log.Printf("[proxy] failed to get file info for %q: %v", filePath, err)
		c.JSON(http.StatusBadGateway, gin.H{"code": 502, "message": "failed to get file"})
		return
	}

	if fileInfo.RawURL == "" {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": "no download URL available"})
		return
	}

	finalURL := rewriteDownloadURL(fileInfo.RawURL, h.Cfg.OpenListURL, h.Cfg.OpenListPublicURL)

	h.DB.Model(&share).UpdateColumn("download_count", share.DownloadCount+1)

	c.Redirect(http.StatusFound, finalURL)
}
