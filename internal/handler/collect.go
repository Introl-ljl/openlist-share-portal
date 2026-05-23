package handler

import (
	"net/http"
	"path"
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
		"max_file_size":   coll.MaxFileSize,
		"allow_folder":    coll.AllowFolder,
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

	maxFileSize := h.Cfg.MaxUploadSize
	if coll.MaxFileSize > 0 {
		maxFileSize = coll.MaxFileSize
	}

	parseMemory := maxFileSize
	const multipartMemoryLimit = 32 << 20
	if parseMemory > multipartMemoryLimit {
		parseMemory = multipartMemoryLimit
	}

	if err := c.Request.ParseMultipartForm(parseMemory); err != nil {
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

	if coll.AllowFolder {
		form, err := c.MultipartForm()
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "invalid form data"})
			return
		}
		files := form.File["files"]
		if len(files) == 0 {
			c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "at least one file is required"})
			return
		}

		var totalSize int64
		for _, fh := range files {
			totalSize += fh.Size
		}
		if totalSize > maxFileSize {
			c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "total file size exceeds maximum upload size"})
			return
		}

		var uploadedNames []string
		submittedPaths := form.Value["paths"]
		if len(submittedPaths) > 0 && len(submittedPaths) != len(files) {
			c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "file paths do not match uploaded files"})
			return
		}

		for _, fh := range files {
			f, err := fh.Open()
			if err != nil {
				c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": "failed to read file"})
				return
			}

			pathValue := ""
			if len(submittedPaths) > 0 {
				pathValue = submittedPaths[len(uploadedNames)]
			}
			relativePath, ok := cleanCollectionUploadPath(fh.Filename, pathValue)
			if !ok {
				c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "invalid file path"})
				return
			}

			storedName := relativePath
			if len(filenameParts) > 0 {
				storedName = strings.Join(filenameParts, "_") + "_" + relativePath
			}

			if err := h.OLClient.FormUploadReader(coll.TargetPath, storedName, f); err != nil {
				f.Close()
				c.JSON(http.StatusBadGateway, gin.H{"code": 502, "message": "failed to upload file"})
				return
			}
			f.Close()
			uploadedNames = append(uploadedNames, storedName)
		}

		submission := model.Submission{
			CollectionLinkID: coll.ID,
			SubmitterName:    submitterName,
			SubmitterID:      submitterID,
			FormData:         formData,
			FileName:         strings.Join(uploadedNames, ", "),
			FileSize:         totalSize,
		}
		if err := h.DB.Create(&submission).Error; err != nil {
			c.JSON(http.StatusOK, gin.H{"code": 200, "message": "success", "data": gin.H{
				"success":    true,
				"file_names": uploadedNames,
				"warning":    "submission recorded with errors",
			}})
			return
		}

		c.JSON(http.StatusOK, gin.H{"code": 200, "message": "success", "data": gin.H{
			"success":    true,
			"file_names": uploadedNames,
		}})
	} else {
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

		if header.Size > maxFileSize {
			c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "file exceeds maximum upload size"})
			return
		}

		if err := h.OLClient.FormUploadReader(coll.TargetPath, storedName, file); err != nil {
			c.JSON(http.StatusBadGateway, gin.H{"code": 502, "message": "failed to upload file"})
			return
		}

		submission := model.Submission{
			CollectionLinkID: coll.ID,
			SubmitterName:    submitterName,
			SubmitterID:      submitterID,
			FormData:         formData,
			FileName:         storedName,
			FileSize:         header.Size,
		}
		if err := h.DB.Create(&submission).Error; err != nil {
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
}

func cleanCollectionUploadPath(filename, submittedPath string) (string, bool) {
	candidate := submittedPath
	if candidate == "" {
		candidate = filename
	}
	candidate = strings.ReplaceAll(candidate, "\\", "/")

	if candidate == "" || path.IsAbs(candidate) || strings.Contains(candidate, "\x00") {
		return "", false
	}

	segments := strings.Split(candidate, "/")
	for _, segment := range segments {
		if segment == "" || segment == "." || segment == ".." {
			return "", false
		}
	}

	cleaned := path.Clean(candidate)
	if cleaned == "." || cleaned == ".." || strings.HasPrefix(cleaned, "../") {
		return "", false
	}
	return cleaned, true
}
