package handler

import (
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/bluore/blog-backend/internal/model"
	"github.com/bluore/blog-backend/internal/repository"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

const (
	MaxTextLength = 100000
	MaxFileSize   = 50 << 20 // 50MB
)

type ClipboardHandler struct {
	repo        *repository.ClipboardRepository
	uploadPath  string
	baseURL     string
}

func NewClipboardHandler(repo *repository.ClipboardRepository, uploadPath string) *ClipboardHandler {
	return &ClipboardHandler{
		repo:       repo,
		uploadPath: uploadPath,
		baseURL:    "/uploads",
	}
}

type ListQuery struct {
	Seed   string `form:"seed" binding:"required"`
	Limit  int    `form:"limit"`
	Offset int    `form:"offset"`
}

type CreateRequest struct {
	Seed    string `json:"seed" binding:"required"`
	Type    string `json:"type" binding:"required,oneof=text image file"`
	Content string `json:"content"`
}

type Response struct {
	Success bool        `json:"success"`
	Data    interface{} `json:"data,omitempty"`
	Total   int64       `json:"total,omitempty"`
}

func (h *ClipboardHandler) List(c *gin.Context) {
	var query ListQuery
	if err := c.ShouldBindQuery(&query); err != nil {
		c.JSON(http.StatusBadRequest, Response{Success: false, Data: err.Error()})
		return
	}

	if query.Limit <= 0 {
		query.Limit = 50
	}

	items, total, err := h.repo.FindBySeed(query.Seed, query.Limit, query.Offset)
	if err != nil {
		c.JSON(http.StatusInternalServerError, Response{Success: false, Data: err.Error()})
		return
	}

	if items == nil {
		items = []model.ClipboardItem{}
	}

	c.JSON(http.StatusOK, Response{
		Success: true,
		Data:    items,
		Total:   total,
	})
}

func (h *ClipboardHandler) Create(c *gin.Context) {
	contentType := c.ContentType()

	if strings.HasPrefix(contentType, "multipart/form-data") {
		h.createFile(c)
		return
	}

	h.createText(c)
}

func (h *ClipboardHandler) createText(c *gin.Context) {
	var req CreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, Response{Success: false, Data: err.Error()})
		return
	}

	if len(req.Content) > MaxTextLength {
		c.JSON(http.StatusBadRequest, Response{Success: false, Data: "text content exceeds maximum length of 100000 characters"})
		return
	}

	item := model.NewClipboardItem(req.Seed, model.ItemType(req.Type), req.Content, "")
	if err := h.repo.Create(item); err != nil {
		c.JSON(http.StatusInternalServerError, Response{Success: false, Data: err.Error()})
		return
	}

	c.JSON(http.StatusCreated, Response{
		Success: true,
		Data:    item,
	})
}

func (h *ClipboardHandler) createFile(c *gin.Context) {
	seed := c.PostForm("seed")
	itemType := c.PostForm("type")

	if seed == "" {
		seed = "public"
	}

	if itemType == "" {
		itemType = "file"
	}

	file, err := c.FormFile("file")
	if err != nil {
		c.JSON(http.StatusBadRequest, Response{Success: false, Data: "file is required"})
		return
	}

	// Check file size
	if file.Size > MaxFileSize {
		c.JSON(http.StatusBadRequest, Response{Success: false, Data: "file size exceeds maximum of 50MB"})
		return
	}

	ext := filepath.Ext(file.Filename)
	filename := uuid.New().String() + ext
	filePath := filepath.Join(h.uploadPath, filename)

	if err := c.SaveUploadedFile(file, filePath); err != nil {
		c.JSON(http.StatusInternalServerError, Response{Success: false, Data: err.Error()})
		return
	}

	content := h.baseURL + "/" + filename
	item := model.NewClipboardItem(seed, model.ItemType(itemType), content, file.Filename)

	if err := h.repo.Create(item); err != nil {
		c.JSON(http.StatusInternalServerError, Response{Success: false, Data: err.Error()})
		return
	}

	c.JSON(http.StatusCreated, Response{
		Success: true,
		Data:    item,
	})
}

func (h *ClipboardHandler) Delete(c *gin.Context) {
	id := c.Param("id")

	item, err := h.repo.FindByID(id)
	if err != nil {
		c.JSON(http.StatusNotFound, Response{Success: false, Data: "item not found"})
		return
	}

	if err := h.repo.Delete(id); err != nil {
		c.JSON(http.StatusInternalServerError, Response{Success: false, Data: err.Error()})
		return
	}

	// Delete associated file if it's image or file type
	if item.Type != model.ItemTypeText && item.Content != "" {
		filename := strings.TrimPrefix(item.Content, h.baseURL+"/")
		if filename != "" {
			filePath := filepath.Join(h.uploadPath, filename)
			_ = removeFile(filePath)
		}
	}

	c.JSON(http.StatusOK, Response{Success: true})
}

func removeFile(path string) error {
	_ = os.Remove(path)
	return nil
}

type Handlers struct {
	Clipboard *ClipboardHandler
}

func init() {
	_ = strconv.IntSize
}
