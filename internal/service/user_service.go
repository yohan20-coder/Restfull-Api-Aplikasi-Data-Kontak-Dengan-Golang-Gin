package service

import (
	"errors"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"

	"go-restful-api/internal/model"
	"go-restful-api/internal/repository"
)

// UserService berisi business logic untuk fitur user.
type UserService struct {
	Repo *repository.UserRepository
}

func NewUserService(repo *repository.UserRepository) *UserService {
	return &UserService{Repo: repo}
}

// Register mendaftarkan user baru.
// Mengembalikan error jika username sudah dipakai.
func (s *UserService) Register(req model.RegisterRequest) (*model.UserResponse, error) {
	// Cek apakah username sudah ada
	existing, err := s.Repo.FindByUsername(req.Username)
	if err != nil {
		return nil, err
	}
	if existing != nil {
		return nil, errors.New("Username already registered")
	}

	// Hash password sebelum disimpan
	hashed, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	user := &model.User{
		Username: req.Username,
		Password: string(hashed),
		Name:     req.Name,
	}

	if err := s.Repo.Save(user); err != nil {
		return nil, err
	}

	return &model.UserResponse{Username: user.Username, Name: user.Name}, nil
}

// Login memverifikasi kredensial dan menerbitkan token baru.
func (s *UserService) Login(req model.LoginRequest) (string, error) {
	user, err := s.Repo.FindByUsername(req.Username)
	if err != nil {
		return "", err
	}
	if user == nil {
		return "", errors.New("Username or password wrong")
	}

	// Verifikasi password
	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(req.Password)); err != nil {
		return "", errors.New("Username or password wrong")
	}

	// Generate UUID sebagai token
	token := uuid.NewString()
	if err := s.Repo.UpdateToken(user.Username, token); err != nil {
		return "", err
	}

	return token, nil
}

// GetCurrent mengembalikan profil user yang sedang login.
func (s *UserService) GetCurrent(username string) (*model.UserResponse, error) {
	user, err := s.Repo.FindByUsername(username)
	if err != nil || user == nil {
		return nil, errors.New("Unauthorized")
	}
	return &model.UserResponse{Username: user.Username, Name: user.Name}, nil
}

// Update memperbarui nama dan/atau password user.
// Hanya field yang diisi yang akan diperbarui.
func (s *UserService) Update(username string, req model.UpdateUserRequest) (*model.UserResponse, error) {
	user, err := s.Repo.FindByUsername(username)
	if err != nil || user == nil {
		return nil, errors.New("Unauthorized")
	}

	if req.Name != "" {
		if len(req.Name) > 100 {
			return nil, errors.New("Name length max 100")
		}
		user.Name = req.Name
	}

	if req.Password != "" {
		hashed, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
		if err != nil {
			return nil, err
		}
		user.Password = string(hashed)
	}

	if err := s.Repo.Update(user); err != nil {
		return nil, err
	}

	return &model.UserResponse{Username: user.Username, Name: user.Name}, nil
}

// Logout menghapus token user (set ke NULL di database).
func (s *UserService) Logout(username string) error {
	return s.Repo.UpdateToken(username, "")
}

// FindByToken digunakan oleh middleware untuk autentikasi.
func (s *UserService) FindByToken(token string) (*model.User, error) {
	return s.Repo.FindByToken(token)
}
