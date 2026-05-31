package repository

import (
	"database/sql"

	"go-restful-api/internal/model"
)

// UserRepository mengelola akses data untuk tabel users.
type UserRepository struct {
	DB *sql.DB
}

func NewUserRepository(db *sql.DB) *UserRepository {
	return &UserRepository{DB: db}
}

// FindByUsername mencari user berdasarkan username.
// Mengembalikan nil, nil jika tidak ditemukan.
func (r *UserRepository) FindByUsername(username string) (*model.User, error) {
	user := &model.User{}
	err := r.DB.QueryRow(
		"SELECT username, password, name, COALESCE(token,'') FROM users WHERE username = ?",
		username,
	).Scan(&user.Username, &user.Password, &user.Name, &user.Token)

	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return user, nil
}

// FindByToken mencari user berdasarkan token.
// Digunakan oleh middleware autentikasi.
func (r *UserRepository) FindByToken(token string) (*model.User, error) {
	user := &model.User{}
	err := r.DB.QueryRow(
		"SELECT username, password, name, COALESCE(token,'') FROM users WHERE token = ?",
		token,
	).Scan(&user.Username, &user.Password, &user.Name, &user.Token)

	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return user, nil
}

// Save menyimpan user baru ke database.
func (r *UserRepository) Save(user *model.User) error {
	_, err := r.DB.Exec(
		"INSERT INTO users (username, password, name) VALUES (?, ?, ?)",
		user.Username, user.Password, user.Name,
	)
	return err
}

// UpdateToken memperbarui token user setelah login/logout.
func (r *UserRepository) UpdateToken(username, token string) error {
	_, err := r.DB.Exec(
		"UPDATE users SET token = ? WHERE username = ?",
		token, username,
	)
	return err
}

// Update memperbarui nama dan/atau password user.
func (r *UserRepository) Update(user *model.User) error {
	_, err := r.DB.Exec(
		"UPDATE users SET name = ?, password = ? WHERE username = ?",
		user.Name, user.Password, user.Username,
	)
	return err
}
