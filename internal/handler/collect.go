package handler

import (
	"io"
	"net/http"
	"path/filepath"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/introl/openlist-ext-web/internal/model"
)

// GetCollection handles GET /api/collect/:code
func (h *Handler) GetCollection(c *gin.Context) {
	code := c.Param("code")
	var coll model.CollectionLink
	if err := h.DB.Where("code = ?", code).First(&coll).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"code": 404, "message": "collection not found"})
		return
	}

	deadlinePassed := coll.Deadline != nil && coll.Deadline.Before(time.Now())
	open := coll.Enabled && !deadlinePassed

	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "success", "data": gin.H{
		"target_path":     coll.TargetPath,
		"deadline":        coll.Deadline,
		"form_fields":     collectionFormFields(coll.FormFields),
		"deadline_passed": deadlinePassed,
		"open":            open,
		"enabled":         coll.Enabled,
	}})
}

// SubmitToCollection handles POST /api/collect/:code/submit
func (h *Handler) SubmitToCollection(c *gin.Context) {
	code := c.Param("code")
	var coll model.CollectionLink
	if err := h.DB.Where("code = ?", code).First(&coll).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"code": 404, "message": "collection not found"})
		return
	}

	if !coll.Enabled {
		c.JSON(http.StatusForbidden, gin.H{"code": 403, "message": "collection is disabled"})
		return
	}

	if coll.Deadline != nil && coll.Deadline.Before(time.Now()) {
		c.JSON(http.StatusGone, gin.H{"code": 410, "message": "submission deadline has passed"})
		return
	}

	// Parse multipart form with size limit
	if err := c.Request.ParseMultipartForm(h.Cfg.MaxUploadSize); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "file too large or invalid form"})
		return
	}

	fields := collectionFormFields(coll.FormFields)
	formData := model.FormData{}
	filenameParts := make([]string, 0, len(fields))
	for i, field := range fields {
		value := strings.TrimSpace(c.PostForm("field_" + field.Key))
		if value == "" && field.Key == "submitter_name" {
			value = strings.TrimSpace(c.PostForm("submitter_name"))
		}
		if value == "" && field.Key == "submitter_id" {
			value = strings.TrimSpace(c.PostForm("submitter_id"))
		}

		if field.Required && value == "" {
			c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": field.Label + " is required"})
			return
		}
		if strings.ContainsAny(value, "/\\") {
			c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": field.Label + " must not contain path separators"})
			return
		}

		formData[field.Key] = value
		if value != "" {
			filenameParts = append(filenameParts, value)
		}
		if i == 0 {
			formData["submitter_name"] = value
		}
		if i == 1 {
			formData["submitter_id"] = value
		}
	}

	submitterName := formData["submitter_name"]
	submitterID := formData["submitter_id"]

	file, header, err := c.Request.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "file is required"})
		return
	}
	defer file.Close()

	originalName := filepath.Base(header.Filename)
	if originalName == "." || originalName == "/" {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "invalid file name"})
		return
	}

	storedName := originalName
	if len(filenameParts) > 0 {
		storedName = strings.Join(filenameParts, "_") + "_" + originalName
	}

	fileContent, err := io.ReadAll(file)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": "failed to read file"})
		return
	}

	if int64(len(fileContent)) > h.Cfg.MaxUploadSize {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "file exceeds maximum upload size"})
		return
	}

	if err := h.OLClient.FormUpload(storedName, coll.TargetPath, fileContent, storedName); err != nil {
		c.JSON(http.StatusBadGateway, gin.H{"code": 502, "message": "failed to upload file"})
		return
	}

	submission := model.Submission{
		CollectionLinkID: coll.ID,
		SubmitterName:    submitterName,
		SubmitterID:      submitterID,
		FormData:         formData,
		FileName:         storedName,
		FileSize:         int64(len(fileContent)),
	}
	if err := h.DB.Create(&submission).Error; err != nil {
		// File was uploaded but we failed to record — log it
		c.JSON(http.StatusOK, gin.H{"code": 200, "message": "success", "data": gin.H{
			"success":   true,
			"file_name": storedName,
			"warning":   "submission recorded with errors",
		}})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "success", "data": gin.H{
		"success":   true,
		"file_name": storedName,
	}})
}
