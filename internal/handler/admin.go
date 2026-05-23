package handler

import (
	"encoding/json"
	"log"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/introl/openlist-ext-web/internal/model"
	"golang.org/x/crypto/bcrypt"
)

// --- Shares CRUD ---

type createShareRequest struct {
	Path          string     `json:"path" binding:"required"`
	SelectedItems []string   `json:"selected_items"`
	Password      string     `json:"password"`
	ExpiresAt     *time.Time `json:"expires_at"`
}

type updateShareRequest struct {
	Path          *string   `json:"path"`
	SelectedItems *[]string `json:"selected_items"`
	Password      *string   `json:"password"`
	ExpiresAt     optionalTime `json:"expires_at"`
}

type optionalTime struct {
	Value *time.Time
	Set   bool
}

func (t *optionalTime) UnmarshalJSON(data []byte) error {
	t.Set = true
	if string(data) == "null" {
		t.Value = nil
		return nil
	}

	var value time.Time
	if err := json.Unmarshal(data, &value); err != nil {
		return err
	}
	t.Value = &value
	return nil
}

func (h *Handler) ListShares(c *gin.Context) {
	var shares []model.ShareLink
	if err := h.DB.Order("id desc").Find(&shares).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": "failed to list shares"})
		return
	}

	type shareWithPasswordStatus struct {
		model.ShareLink
		HasPassword bool `json:"has_password"`
	}

	enriched := make([]shareWithPasswordStatus, len(shares))
	for i, share := range shares {
		enriched[i] = shareWithPasswordStatus{
			ShareLink:   share,
			HasPassword: share.PasswordHash != "",
		}
	}

	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "success", "data": enriched})
}

func (h *Handler) CreateShare(c *gin.Context) {
	var req createShareRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "path is required"})
		return
	}

	share := model.ShareLink{
		Code:          generateCode(12),
		Path:          req.Path,
		SelectedItems: req.SelectedItems,
		ExpiresAt:     req.ExpiresAt,
		Enabled:       true,
	}

	if req.Password != "" {
		hash, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": "failed to hash password"})
			return
		}
		share.PasswordHash = string(hash)
	}

	if err := h.DB.Create(&share).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": "failed to create share"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "success", "data": share})
}

func (h *Handler) UpdateShare(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "invalid id"})
		return
	}

	var share model.ShareLink
	if err := h.DB.First(&share, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"code": 404, "message": "share not found"})
		return
	}

	var req updateShareRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "invalid request"})
		return
	}

	updates := map[string]interface{}{}
	if req.Path != nil {
		updates["path"] = *req.Path
	}
	if req.SelectedItems != nil {
		updates["selected_items"] = model.StringList(*req.SelectedItems)
	}
	if req.Password != nil {
		if *req.Password == "" {
			updates["password_hash"] = ""
		} else {
			hash, err := bcrypt.GenerateFromPassword([]byte(*req.Password), bcrypt.DefaultCost)
			if err == nil {
				updates["password_hash"] = string(hash)
			}
		}
	}
	if req.ExpiresAt.Set {
		updates["expires_at"] = req.ExpiresAt.Value
	}

	if err := h.DB.Model(&share).Updates(updates).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": "failed to update share"})
		return
	}

	h.DB.First(&share, id)
	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "success", "data": share})
}

func (h *Handler) DeleteShare(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "invalid id"})
		return
	}

	if err := h.DB.Delete(&model.ShareLink{}, id).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": "failed to delete share"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "success"})
}

func (h *Handler) ToggleShare(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "invalid id"})
		return
	}

	var share model.ShareLink
	if err := h.DB.First(&share, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"code": 404, "message": "share not found"})
		return
	}

	share.Enabled = !share.Enabled
	h.DB.Save(&share)

	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "success", "data": share})
}

func (h *Handler) ShareStats(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "invalid id"})
		return
	}

	var share model.ShareLink
	if err := h.DB.First(&share, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"code": 404, "message": "share not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "success", "data": gin.H{
		"id":             share.ID,
		"code":           share.Code,
		"path":           share.Path,
		"download_count": share.DownloadCount,
		"enabled":        share.Enabled,
		"expires_at":     share.ExpiresAt,
		"created_at":     share.CreatedAt,
		"has_password":   share.PasswordHash != "",
	}})
}

// --- Collections CRUD ---

type createCollectionRequest struct {
	TargetPath  string           `json:"target_path" binding:"required"`
	Deadline    *time.Time       `json:"deadline"`
	FormFields  model.FormFields `json:"form_fields"`
	MaxFileSize int64            `json:"max_file_size"`
	AllowFolder bool             `json:"allow_folder"`
}

type updateCollectionRequest struct {
	TargetPath  *string           `json:"target_path"`
	Deadline    optionalTime      `json:"deadline"`
	FormFields  *model.FormFields `json:"form_fields"`
	MaxFileSize *int64            `json:"max_file_size"`
	AllowFolder *bool             `json:"allow_folder"`
}

func (h *Handler) ListCollections(c *gin.Context) {
	var collections []model.CollectionLink
	if err := h.DB.Order("id desc").Find(&collections).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": "failed to list collections"})
		return
	}

	// Enrich with submission counts
	type result struct {
		CollectionLinkID uint
		Count            int64
	}
	var counts []result
	h.DB.Model(&model.Submission{}).
		Select("collection_link_id, count(*) as count").
		Group("collection_link_id").
		Scan(&counts)

	countMap := make(map[uint]int64)
	for _, r := range counts {
		countMap[r.CollectionLinkID] = r.Count
	}

	type collectionWithCount struct {
		model.CollectionLink
		SubmissionCount int64 `json:"submission_count"`
	}

	enriched := make([]collectionWithCount, len(collections))
	for i, c := range collections {
		enriched[i] = collectionWithCount{
			CollectionLink:  c,
			SubmissionCount: countMap[c.ID],
		}
	}

	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "success", "data": enriched})
}

func (h *Handler) CreateCollection(c *gin.Context) {
	var req createCollectionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "target_path is required"})
		return
	}

	formFields, err := normalizeCollectionFormFields(req.FormFields)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}

	coll := model.CollectionLink{
		Code:        generateCode(12),
		TargetPath:  req.TargetPath,
		Deadline:    req.Deadline,
		FormFields:  formFields,
		MaxFileSize: req.MaxFileSize,
		AllowFolder: req.AllowFolder,
		Enabled:     true,
	}

	if err := h.DB.Create(&coll).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": "failed to create collection"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "success", "data": coll})
}

func (h *Handler) UpdateCollection(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "invalid id"})
		return
	}

	var coll model.CollectionLink
	if err := h.DB.First(&coll, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"code": 404, "message": "collection not found"})
		return
	}

	var req updateCollectionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "invalid request"})
		return
	}

	updates := map[string]interface{}{}
	if req.TargetPath != nil {
		updates["target_path"] = *req.TargetPath
	}
	if req.Deadline.Set {
		updates["deadline"] = req.Deadline.Value
	}
	if req.FormFields != nil {
		formFields, err := normalizeCollectionFormFields(*req.FormFields)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
			return
		}
		updates["form_fields"] = formFields
	}
	if req.MaxFileSize != nil {
		updates["max_file_size"] = *req.MaxFileSize
	}
	if req.AllowFolder != nil {
		updates["allow_folder"] = *req.AllowFolder
	}

	if err := h.DB.Model(&coll).Updates(updates).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": "failed to update collection"})
		return
	}

	h.DB.First(&coll, id)
	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "success", "data": coll})
}

func (h *Handler) DeleteCollection(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "invalid id"})
		return
	}

	// Delete associated submissions first
	h.DB.Where("collection_link_id = ?", id).Delete(&model.Submission{})

	if err := h.DB.Delete(&model.CollectionLink{}, id).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": "failed to delete collection"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "success"})
}

func (h *Handler) ToggleCollection(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "invalid id"})
		return
	}

	var coll model.CollectionLink
	if err := h.DB.First(&coll, id).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"code": 404, "message": "collection not found"})
		return
	}

	coll.Enabled = !coll.Enabled
	h.DB.Save(&coll)

	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "success", "data": coll})
}

func (h *Handler) CollectionSubmissions(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "invalid id"})
		return
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	perPage, _ := strconv.Atoi(c.DefaultQuery("per_page", "50"))
	if page < 1 {
		page = 1
	}
	if perPage < 1 || perPage > 200 {
		perPage = 50
	}

	var total int64
	h.DB.Model(&model.Submission{}).Where("collection_link_id = ?", id).Count(&total)

	var submissions []model.Submission
	if err := h.DB.Where("collection_link_id = ?", id).
		Order("id desc").
		Offset((page - 1) * perPage).
		Limit(perPage).
		Find(&submissions).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": "failed to list submissions"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "success", "data": gin.H{
		"content":  submissions,
		"total":    total,
		"page":     page,
		"per_page": perPage,
	}})
}

// --- Dirs proxy ---

func (h *Handler) ListDirs(c *gin.Context) {
	path := c.Query("path")
	if path == "" {
		path = "/"
	}

	data, err := h.OLClient.ListDirs(path)
	if err != nil {
		log.Printf("[ListDirs] error: %v", err)
		c.JSON(http.StatusBadGateway, gin.H{"code": 502, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "success", "data": data})
}

// --- Files proxy ---

func (h *Handler) ListFiles(c *gin.Context) {
	path := c.Query("path")
	if path == "" {
		path = "/"
	}

	data, err := h.OLClient.ListFiles(path, "", 0, 0)
	if err != nil {
		log.Printf("[ListFiles] error: %v", err)
		c.JSON(http.StatusBadGateway, gin.H{"code": 502, "message": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "success", "data": data})
}
