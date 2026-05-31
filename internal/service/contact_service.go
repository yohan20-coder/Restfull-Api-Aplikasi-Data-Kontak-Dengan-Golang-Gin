package service

import (
	"errors"
	"math"

	"go-restful-api/internal/model"
	"go-restful-api/internal/repository"
)

// ContactService berisi business logic untuk fitur contact.
type ContactService struct {
	Repo *repository.ContactRepository
}

func NewContactService(repo *repository.ContactRepository) *ContactService {
	return &ContactService{Repo: repo}
}

// Create membuat contact baru untuk user yang sedang login.
func (s *ContactService) Create(username string, req model.CreateContactRequest) (*model.ContactResponse, error) {
	contact := &model.Contact{
		Username:  username,
		FirstName: req.FirstName,
		LastName:  req.LastName,
		Email:     req.Email,
		Phone:     req.Phone,
	}

	if err := s.Repo.Save(contact); err != nil {
		return nil, err
	}

	return toContactResponse(contact), nil
}

// Get mengambil satu contact berdasarkan ID.
// Mengembalikan error jika tidak ditemukan atau bukan milik user.
func (s *ContactService) Get(username string, id int) (*model.ContactResponse, error) {
	contact, err := s.Repo.FindByID(id, username)
	if err != nil {
		return nil, err
	}
	if contact == nil {
		return nil, errors.New("Contact is not found")
	}
	return toContactResponse(contact), nil
}

// Update memperbarui data contact.
func (s *ContactService) Update(username string, id int, req model.UpdateContactRequest) (*model.ContactResponse, error) {
	contact, err := s.Repo.FindByID(id, username)
	if err != nil {
		return nil, err
	}
	if contact == nil {
		return nil, errors.New("Contact is not found")
	}

	contact.FirstName = req.FirstName
	contact.LastName = req.LastName
	contact.Email = req.Email
	contact.Phone = req.Phone

	if err := s.Repo.Update(contact); err != nil {
		return nil, err
	}

	return toContactResponse(contact), nil
}

// Delete menghapus contact berdasarkan ID.
func (s *ContactService) Delete(username string, id int) error {
	contact, err := s.Repo.FindByID(id, username)
	if err != nil {
		return err
	}
	if contact == nil {
		return errors.New("Contact is not found")
	}
	return s.Repo.Delete(id, username)
}

// Search mencari contacts dengan filter dan paginasi.
func (s *ContactService) Search(username string, req model.SearchContactRequest) (*model.ContactListResponse, error) {
	// Validasi dan normalisasi pagination
	if req.Page < 1 {
		req.Page = 1
	}
	if req.Size < 1 {
		req.Size = 10
	}

	contacts, total, err := s.Repo.Search(username, req)
	if err != nil {
		return nil, err
	}

	// Hitung total halaman
	totalPage := int(math.Ceil(float64(total) / float64(req.Size)))
	if totalPage < 1 {
		totalPage = 1
	}

	// Konversi ke response
	var responses []model.ContactResponse
	for _, c := range contacts {
		responses = append(responses, *toContactResponse(&c))
	}
	if responses == nil {
		responses = []model.ContactResponse{}
	}

	return &model.ContactListResponse{
		Data: responses,
		Paging: model.PageMetadata{
			Page:      req.Page,
			TotalPage: totalPage,
			TotalItem: total,
		},
	}, nil
}

// toContactResponse mengkonversi model Contact ke ContactResponse.
func toContactResponse(c *model.Contact) *model.ContactResponse {
	return &model.ContactResponse{
		ID:        c.ID,
		FirstName: c.FirstName,
		LastName:  c.LastName,
		Email:     c.Email,
		Phone:     c.Phone,
	}
}
