package handler

import (
	"archive/zip"
	"fmt"
	"io"
	"log"
	"net/http"
	"path"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/introl/openlist-ext-web/internal/model"
)

// BatchDownload handles GET /api/proxy/download/batch?share=code&paths=p1&paths=p2&token=xxx
// It validates access, streams selected files/dirs as a ZIP archive.
func (h *Handler) BatchDownload(c *gin.Context) {
	shareCode := c.Query("share")
	paths := c.QueryArray("paths")
	tokenStr := c.Query("token")

	if shareCode == "" || len(paths) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "share and paths required"})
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

	for _, p := range paths {
		if !validatePathScope(claims.ScopePath, claims.SelectedItems, p) {
			c.JSON(http.StatusForbidden, gin.H{"code": 403, "message": "access denied for path: " + p})
			return
		}
	}

	c.Header("Content-Type", "application/zip")
	c.Header("Content-Disposition", fmt.Sprintf(`attachment; filename="share-%s.zip"`, shareCode))

	zipWriter := zip.NewWriter(c.Writer)
	defer zipWriter.Close()

	for _, filePath := range paths {
		if err := h.addToZip(zipWriter, filePath, claims.ScopePath); err != nil {
			log.Printf("[batch] failed to add %q to zip: %v", filePath, err)
		}
	}

	h.DB.Model(&share).UpdateColumn("download_count", share.DownloadCount+1)
}

// addToZip adds a file or directory (recursively) to the zip writer.
// zipPath is the relative path inside the ZIP archive.
func (h *Handler) addToZip(zw *zip.Writer, filePath, scopePath string) error {
	fileInfo, err := h.OLClient.GetFile(filePath)
	if err != nil {
		return fmt.Errorf("get file info %q: %w", filePath, err)
	}

	relPath := relativeZipPath(scopePath, filePath)

	if !fileInfo.IsDir {
		return h.addFileToZip(zw, filePath, relPath)
	}

	return h.addDirToZip(zw, filePath, relPath)
}

func (h *Handler) addFileToZip(zw *zip.Writer, filePath, zipPath string) error {
	fileInfo, err := h.OLClient.GetFile(filePath)
	if err != nil {
		return fmt.Errorf("get file %q: %w", filePath, err)
	}

	if fileInfo.RawURL == "" {
		return fmt.Errorf("no download URL for %q", filePath)
	}

	finalURL := rewriteDownloadURL(fileInfo.RawURL, h.Cfg.OpenListURL, h.Cfg.OpenListPublicURL)

	resp, err := http.Get(finalURL)
	if err != nil {
		return fmt.Errorf("fetch %q: %w", filePath, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("fetch %q: status %d", filePath, resp.StatusCode)
	}

	w, err := zw.Create(zipPath)
	if err != nil {
		return fmt.Errorf("zip create %q: %w", zipPath, err)
	}

	if _, err := io.Copy(w, resp.Body); err != nil {
		return fmt.Errorf("zip write %q: %w", zipPath, err)
	}

	return nil
}

func (h *Handler) addDirToZip(zw *zip.Writer, dirPath, zipDirPath string) error {
	data, err := h.OLClient.ListFiles(dirPath, "", 0, 0)
	if err != nil {
		return fmt.Errorf("list dir %q: %w", dirPath, err)
	}

	for _, item := range data.Content {
		childPath := path.Join(dirPath, item.Name)
		childZipPath := zipDirPath + "/" + item.Name

		if item.IsDir {
			if err := h.addDirToZip(zw, childPath, childZipPath); err != nil {
				return err
			}
		} else {
			if err := h.addFileToZip(zw, childPath, childZipPath); err != nil {
				return err
			}
		}
	}

	return nil
}

// relativeZipPath computes the relative path inside the ZIP from the scope root.
func relativeZipPath(scopePath, filePath string) string {
	scope := path.Clean("/" + scopePath)
	target := path.Clean("/" + filePath)

	if scope == "/" {
		return strings.TrimPrefix(target, "/")
	}

	rel := strings.TrimPrefix(target, scope+"/")
	if rel == target {
		rel = path.Base(target)
	}
	return rel
}
