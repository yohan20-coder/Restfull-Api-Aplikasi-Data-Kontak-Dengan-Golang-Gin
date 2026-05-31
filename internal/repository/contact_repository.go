package repository

import (
	"database/sql"
	"fmt"
	"strings"

	"go-restful-api/internal/model"
)

// ContactRepository mengelola akses data untuk tabel contacts.
type ContactRepository struct {
	DB *sql.DB
}

func NewContactRepository(db *sql.DB) *ContactRepository {
	return &ContactRepository{DB: db}
}

// Save menyimpan contact baru dan mengembalikan ID yang digenerate.
func (r *ContactRepository) Save(contact *model.Contact) error {
	result, err := r.DB.Exec(
		`INSERT INTO contacts (username, first_name, last_name, email, phone)
		 VALUES (?, ?, ?, ?, ?)`,
		contact.Username, contact.FirstName, contact.LastName,
		contact.Email, contact.Phone,
	)
	if err != nil {
		return err
	}
	id, err := result.LastInsertId()
	if err != nil {
		return err
	}
	contact.ID = int(id)
	return nil
}

// FindByID mencari contact berdasarkan id dan username pemilik.
// Username digunakan agar user tidak bisa akses contact milik orang lain.
func (r *ContactRepository) FindByID(id int, username string) (*model.Contact, error) {
	c := &model.Contact{}
	err := r.DB.QueryRow(
		`SELECT id, username, first_name,
		        COALESCE(last_name,''), COALESCE(email,''), COALESCE(phone,'')
		 FROM contacts WHERE id = ? AND username = ?`,
		id, username,
	).Scan(&c.ID, &c.Username, &c.FirstName, &c.LastName, &c.Email, &c.Phone)

	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return c, nil
}

// Update memperbarui data contact.
func (r *ContactRepository) Update(contact *model.Contact) error {
	_, err := r.DB.Exec(
		`UPDATE contacts SET first_name=?, last_name=?, email=?, phone=?
		 WHERE id=? AND username=?`,
		contact.FirstName, contact.LastName, contact.Email, contact.Phone,
		contact.ID, contact.Username,
	)
	return err
}

// Delete menghapus contact berdasarkan id dan username pemilik.
func (r *ContactRepository) Delete(id int, username string) error {
	_, err := r.DB.Exec(
		"DELETE FROM contacts WHERE id = ? AND username = ?",
		id, username,
	)
	return err
}

// Search mencari contacts dengan filter opsional dan paginasi.
func (r *ContactRepository) Search(username string, req model.SearchContactRequest) ([]model.Contact, int, error) {
	// Bangun query dinamis berdasarkan filter yang diberikan
	args := []interface{}{username}
	conditions := []string{"username = ?"}

	if req.Name != "" {
		conditions = append(conditions, "(first_name LIKE ? OR last_name LIKE ?)")
		like := "%" + req.Name + "%"
		args = append(args, like, like)
	}
	if req.Email != "" {
		conditions = append(conditions, "email LIKE ?")
		args = append(args, "%"+req.Email+"%")
	}
	if req.Phone != "" {
		conditions = append(conditions, "phone LIKE ?")
		args = append(args, "%"+req.Phone+"%")
	}

	where := "WHERE " + strings.Join(conditions, " AND ")

	// Hitung total data untuk metadata paginasi
	var total int
	countQuery := fmt.Sprintf("SELECT COUNT(*) FROM contacts %s", where)
	if err := r.DB.QueryRow(countQuery, args...).Scan(&total); err != nil {
		return nil, 0, err
	}

	// Query data dengan limit dan offset
	offset := (req.Page - 1) * req.Size
	dataArgs := append(args, req.Size, offset)
	dataQuery := fmt.Sprintf(
		`SELECT id, username, first_name,
		        COALESCE(last_name,''), COALESCE(email,''), COALESCE(phone,'')
		 FROM contacts %s LIMIT ? OFFSET ?`, where,
	)

	rows, err := r.DB.Query(dataQuery, dataArgs...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	var contacts []model.Contact
	for rows.Next() {
		var c model.Contact
		if err := rows.Scan(&c.ID, &c.Username, &c.FirstName, &c.LastName, &c.Email, &c.Phone); err != nil {
			return nil, 0, err
		}
		contacts = append(contacts, c)
	}
	return contacts, total, nil
}
