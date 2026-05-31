package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"go-restful-api/internal/model"
	"go-restful-api/internal/service"
)

// UserHandler menangani semua HTTP request yang berkaitan dengan user.
type UserHandler struct {
	Service *service.UserService
}

func NewUserHandler(svc *service.UserService) *UserHandler {
	return &UserHandler{Service: svc}
}

// Register godoc
// POST /api/users
// Mendaftarkan user baru.
func (h *UserHandler) Register(c *gin.Context) {
	var req model.RegisterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"errors": err.Error()})
		return
	}

	resp, err := h.Service.Register(req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"errors": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": resp})
}

// Login godoc
// POST /api/users/login
// Login dan mendapatkan token.
func (h *UserHandler) Login(c *gin.Context) {
	var req model.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"errors": err.Error()})
		return
	}

	token, err := h.Service.Login(req)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"errors": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": gin.H{"token": token}})
}

// GetCurrent godoc
// GET /api/users/current
// Mengembalikan profil user yang sedang login.
func (h *UserHandler) GetCurrent(c *gin.Context) {
	username := c.GetString("username")

	resp, err := h.Service.GetCurrent(username)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"errors": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": resp})
}

// Update godoc
// PATCH /api/users/current
// Memperbarui profil user (nama dan/atau password).
func (h *UserHandler) Update(c *gin.Context) {
	username := c.GetString("username")

	var req model.UpdateUserRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"errors": err.Error()})
		return
	}

	resp, err := h.Service.Update(username, req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"errors": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": resp})
}

// Logout godoc
// DELETE /api/users/logout
// Menghapus token user (logout).
func (h *UserHandler) Logout(c *gin.Context) {
	username := c.GetString("username")

	if err := h.Service.Logout(username); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"errors": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": "OK"})
}
