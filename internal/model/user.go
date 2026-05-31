package model

// User adalah model tabel users di database.
type User struct {
	Username string `json:"username"`
	Password string `json:"-"`       // tidak pernah dikirim ke response
	Name     string `json:"name"`
	Token    string `json:"token,omitempty"`
}

// RegisterRequest adalah request body untuk registrasi user.
type RegisterRequest struct {
	Username string `json:"username" binding:"required,min=1,max=100"`
	Password string `json:"password" binding:"required,min=1,max=100"`
	Name     string `json:"name"     binding:"required,min=1,max=100"`
}

// LoginRequest adalah request body untuk login.
type LoginRequest struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

// UpdateUserRequest adalah request body untuk update profil user.
// Semua field optional.
type UpdateUserRequest struct {
	Name     string `json:"name"`
	Password string `json:"password"`
}

// UserResponse adalah data user yang dikembalikan ke client.
type UserResponse struct {
	Username string `json:"username"`
	Name     string `json:"name"`
}
