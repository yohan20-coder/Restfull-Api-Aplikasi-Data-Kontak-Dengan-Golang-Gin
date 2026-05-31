package service

import (
	"errors"

	"go-restful-api/internal/model"
	"go-restful-api/internal/repository"
)

// AddressService berisi business logic untuk fitur address.
type AddressService struct {
	AddressRepo *repository.AddressRepository
	ContactRepo *repository.ContactRepository
}

func NewAddressService(addrRepo *repository.AddressRepository, contactRepo *repository.ContactRepository) *AddressService {
	return &AddressService{AddressRepo: addrRepo, ContactRepo: contactRepo}
}

// verifyContact memastikan contact ada dan milik user yang sedang login.
func (s *AddressService) verifyContact(contactID int, username string) error {
	contact, err := s.ContactRepo.FindByID(contactID, username)
	if err != nil {
		return err
	}
	if contact == nil {
		return errors.New("contact is not found")
	}
	return nil
}

// Create membuat address baru untuk sebuah contact.
func (s *AddressService) Create(username string, contactID int, req model.CreateAddressRequest) (*model.AddressResponse, error) {
	if err := s.verifyContact(contactID, username); err != nil {
		return nil, err
	}

	address := &model.Address{
		ContactID:  contactID,
		Street:     req.Street,
		City:       req.City,
		Province:   req.Province,
		Country:    req.Country,
		PostalCode: req.PostalCode,
	}

	if err := s.AddressRepo.Save(address); err != nil {
		return nil, err
	}

	return toAddressResponse(address), nil
}

// Get mengambil satu address berdasarkan ID.
func (s *AddressService) Get(username string, contactID, addressID int) (*model.AddressResponse, error) {
	if err := s.verifyContact(contactID, username); err != nil {
		return nil, err
	}

	address, err := s.AddressRepo.FindByID(addressID, contactID)
	if err != nil {
		return nil, err
	}
	if address == nil {
		return nil, errors.New("address is not found")
	}

	return toAddressResponse(address), nil
}

// List mengambil semua address dari sebuah contact.
func (s *AddressService) List(username string, contactID int) ([]model.AddressResponse, error) {
	if err := s.verifyContact(contactID, username); err != nil {
		return nil, err
	}

	addresses, err := s.AddressRepo.FindAllByContactID(contactID)
	if err != nil {
		return nil, err
	}

	var responses []model.AddressResponse
	for _, a := range addresses {
		responses = append(responses, *toAddressResponse(&a))
	}
	if responses == nil {
		responses = []model.AddressResponse{}
	}

	return responses, nil
}

// Update memperbarui data address.
func (s *AddressService) Update(username string, contactID, addressID int, req model.UpdateAddressRequest) (*model.AddressResponse, error) {
	if err := s.verifyContact(contactID, username); err != nil {
		return nil, err
	}

	address, err := s.AddressRepo.FindByID(addressID, contactID)
	if err != nil {
		return nil, err
	}
	if address == nil {
		return nil, errors.New("address is not found")
	}

	address.Street = req.Street
	address.City = req.City
	address.Province = req.Province
	address.Country = req.Country
	address.PostalCode = req.PostalCode

	if err := s.AddressRepo.Update(address); err != nil {
		return nil, err
	}

	return toAddressResponse(address), nil
}

// Delete menghapus address berdasarkan ID.
func (s *AddressService) Delete(username string, contactID, addressID int) error {
	if err := s.verifyContact(contactID, username); err != nil {
		return err
	}

	address, err := s.AddressRepo.FindByID(addressID, contactID)
	if err != nil {
		return err
	}
	if address == nil {
		return errors.New("address is not found")
	}

	return s.AddressRepo.Delete(addressID, contactID)
}

// toAddressResponse mengkonversi model Address ke AddressResponse.
func toAddressResponse(a *model.Address) *model.AddressResponse {
	return &model.AddressResponse{
		ID:         a.ID,
		Street:     a.Street,
		City:       a.City,
		Province:   a.Province,
		Country:    a.Country,
		PostalCode: a.PostalCode,
	}
}
