package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"go-restful-api/internal/model"
	"go-restful-api/internal/service"
)

// ContactHandler menangani semua HTTP request yang berkaitan dengan contact.
type ContactHandler struct {
	Service *service.ContactService
}

func NewContactHandler(svc *service.ContactService) *ContactHandler {
	return &ContactHandler{Service: svc}
}

// parseContactID mengekstrak contact ID dari URL param dan memvalidasinya.
func parseContactID(c *gin.Context) (int, bool) {
	id, err := strconv.Atoi(c.Param("contactId"))
	if err != nil || id <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"errors": "Invalid contact ID"})
		return 0, false
	}
	return id, true
}

// Create godoc
// POST /api/contacts
// Membuat contact baru.
func (h *ContactHandler) Create(c *gin.Context) {
	username := c.GetString("username")

	var req model.CreateContactRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"errors": err.Error()})
		return
	}

	resp, err := h.Service.Create(username, req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"errors": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": resp})
}

// Get godoc
// GET /api/contacts/:id
// Mengambil detail satu contact.
func (h *ContactHandler) Get(c *gin.Context) {
	username := c.GetString("username")
	id, ok := parseContactID(c)
	if !ok {
		return
	}

	resp, err := h.Service.Get(username, id)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"errors": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": resp})
}

// Update godoc
// PUT /api/contacts/:id
// Memperbarui data contact.
func (h *ContactHandler) Update(c *gin.Context) {
	username := c.GetString("username")
	id, ok := parseContactID(c)
	if !ok {
		return
	}

	var req model.UpdateContactRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"errors": err.Error()})
		return
	}

	resp, err := h.Service.Update(username, id, req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"errors": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": resp})
}

// Delete godoc
// DELETE /api/contacts/:id
// Menghapus contact.
func (h *ContactHandler) Delete(c *gin.Context) {
	username := c.GetString("username")
	id, ok := parseContactID(c)
	if !ok {
		return
	}

	if err := h.Service.Delete(username, id); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"errors": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": "OK"})
}

// Search godoc
// GET /api/contacts
// Mencari contacts dengan filter dan paginasi.
func (h *ContactHandler) Search(c *gin.Context) {
	username := c.GetString("username")

	var req model.SearchContactRequest
	if err := c.ShouldBindQuery(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"errors": err.Error()})
		return
	}

	result, err := h.Service.Search(username, req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"errors": err.Error()})
		return
	}

	c.JSON(http.StatusOK, result)
}
