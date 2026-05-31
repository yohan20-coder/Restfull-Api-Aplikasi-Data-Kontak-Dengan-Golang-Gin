package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"go-restful-api/internal/model"
	"go-restful-api/internal/service"
)

// AddressHandler menangani semua HTTP request yang berkaitan dengan address.
type AddressHandler struct {
	Service *service.AddressService
}

func NewAddressHandler(svc *service.AddressService) *AddressHandler {
	return &AddressHandler{Service: svc}
}

// parseIDs mengekstrak contactId dan addressId (opsional) dari URL param.
func parseIDs(c *gin.Context, withAddressID bool) (int, int, bool) {
	contactID, err := strconv.Atoi(c.Param("contactId"))
	if err != nil || contactID <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"errors": "Invalid contact ID"})
		return 0, 0, false
	}

	if !withAddressID {
		return contactID, 0, true
	}

	addressID, err := strconv.Atoi(c.Param("addressId"))
	if err != nil || addressID <= 0 {
		c.JSON(http.StatusBadRequest, gin.H{"errors": "Invalid address ID"})
		return 0, 0, false
	}

	return contactID, addressID, true
}

// Create godoc
// POST /api/contacts/:contactId/addresses
// Membuat address baru untuk sebuah contact.
func (h *AddressHandler) Create(c *gin.Context) {
	username := c.GetString("username")
	contactID, _, ok := parseIDs(c, false)
	if !ok {
		return
	}

	var req model.CreateAddressRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"errors": err.Error()})
		return
	}

	resp, err := h.Service.Create(username, contactID, req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"errors": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": resp})
}

// Get godoc
// GET /api/contacts/:contactId/addresses/:addressId
// Mengambil detail satu address.
func (h *AddressHandler) Get(c *gin.Context) {
	username := c.GetString("username")
	contactID, addressID, ok := parseIDs(c, true)
	if !ok {
		return
	}

	resp, err := h.Service.Get(username, contactID, addressID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"errors": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": resp})
}

// List godoc
// GET /api/contacts/:contactId/addresses
// Mengambil semua address dari sebuah contact.
func (h *AddressHandler) List(c *gin.Context) {
	username := c.GetString("username")
	contactID, _, ok := parseIDs(c, false)
	if !ok {
		return
	}

	responses, err := h.Service.List(username, contactID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"errors": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": responses})
}

// Update godoc
// PUT /api/contacts/:contactId/addresses/:addressId
// Memperbarui data address.
func (h *AddressHandler) Update(c *gin.Context) {
	username := c.GetString("username")
	contactID, addressID, ok := parseIDs(c, true)
	if !ok {
		return
	}

	var req model.UpdateAddressRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"errors": err.Error()})
		return
	}

	resp, err := h.Service.Update(username, contactID, addressID, req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"errors": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": resp})
}

// Delete godoc
// DELETE /api/contacts/:contactId/addresses/:addressId
// Menghapus address.
func (h *AddressHandler) Delete(c *gin.Context) {
	username := c.GetString("username")
	contactID, addressID, ok := parseIDs(c, true)
	if !ok {
		return
	}

	if err := h.Service.Delete(username, contactID, addressID); err != nil {
		c.JSON(http.StatusNotFound, gin.H{"errors": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": "OK"})
}
