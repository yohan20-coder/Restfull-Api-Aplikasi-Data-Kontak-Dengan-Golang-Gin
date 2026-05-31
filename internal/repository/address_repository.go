package repository

import (
	"database/sql"

	"go-restful-api/internal/model"
)

// AddressRepository mengelola akses data untuk tabel addresses.
type AddressRepository struct {
	DB *sql.DB
}

func NewAddressRepository(db *sql.DB) *AddressRepository {
	return &AddressRepository{DB: db}
}

// Save menyimpan address baru.
func (r *AddressRepository) Save(address *model.Address) error {
	result, err := r.DB.Exec(
		`INSERT INTO addresses (contact_id, street, city, province, country, postal_code)
		 VALUES (?, ?, ?, ?, ?, ?)`,
		address.ContactID, address.Street, address.City,
		address.Province, address.Country, address.PostalCode,
	)
	if err != nil {
		return err
	}
	id, err := result.LastInsertId()
	if err != nil {
		return err
	}
	address.ID = int(id)
	return nil
}

// FindByID mencari address berdasarkan id dan contact_id.
func (r *AddressRepository) FindByID(id, contactID int) (*model.Address, error) {
	a := &model.Address{}
	err := r.DB.QueryRow(
		`SELECT id, contact_id,
		        COALESCE(street,''), COALESCE(city,''), COALESCE(province,''),
		        country, COALESCE(postal_code,'')
		 FROM addresses WHERE id = ? AND contact_id = ?`,
		id, contactID,
	).Scan(&a.ID, &a.ContactID, &a.Street, &a.City, &a.Province, &a.Country, &a.PostalCode)

	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return a, nil
}

// FindAllByContactID mengambil semua address milik sebuah contact.
func (r *AddressRepository) FindAllByContactID(contactID int) ([]model.Address, error) {
	rows, err := r.DB.Query(
		`SELECT id, contact_id,
		        COALESCE(street,''), COALESCE(city,''), COALESCE(province,''),
		        country, COALESCE(postal_code,'')
		 FROM addresses WHERE contact_id = ?`,
		contactID,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var addresses []model.Address
	for rows.Next() {
		var a model.Address
		if err := rows.Scan(&a.ID, &a.ContactID, &a.Street, &a.City, &a.Province, &a.Country, &a.PostalCode); err != nil {
			return nil, err
		}
		addresses = append(addresses, a)
	}
	return addresses, nil
}

// Update memperbarui data address.
func (r *AddressRepository) Update(address *model.Address) error {
	_, err := r.DB.Exec(
		`UPDATE addresses SET street=?, city=?, province=?, country=?, postal_code=?
		 WHERE id=? AND contact_id=?`,
		address.Street, address.City, address.Province,
		address.Country, address.PostalCode,
		address.ID, address.ContactID,
	)
	return err
}

// Delete menghapus address berdasarkan id dan contact_id.
func (r *AddressRepository) Delete(id, contactID int) error {
	_, err := r.DB.Exec(
		"DELETE FROM addresses WHERE id = ? AND contact_id = ?",
		id, contactID,
	)
	return err
}
