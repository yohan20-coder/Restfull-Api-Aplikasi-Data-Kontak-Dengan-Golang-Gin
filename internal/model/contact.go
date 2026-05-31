package model

// Contact adalah model tabel contacts di database.
type Contact struct {
	ID        int    `json:"id"`
	Username  string `json:"-"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name,omitempty"`
	Email     string `json:"email,omitempty"`
	Phone     string `json:"phone,omitempty"`
}

// CreateContactRequest adalah request body untuk membuat contact baru.
type CreateContactRequest struct {
	FirstName string `json:"first_name" binding:"required,min=1,max=100"`
	LastName  string `json:"last_name"  binding:"omitempty,max=100"`
	Email     string `json:"email"      binding:"omitempty,email,max=200"`
	Phone     string `json:"phone"      binding:"omitempty,max=20"`
}

// UpdateContactRequest adalah request body untuk update contact.
type UpdateContactRequest struct {
	FirstName string `json:"first_name" binding:"required,min=1,max=100"`
	LastName  string `json:"last_name"  binding:"omitempty,max=100"`
	Email     string `json:"email"      binding:"omitempty,email,max=200"`
	Phone     string `json:"phone"      binding:"omitempty,max=20"`
}

// SearchContactRequest adalah query param untuk pencarian contact.
type SearchContactRequest struct {
	Name  string `form:"name"`
	Email string `form:"email"`
	Phone string `form:"phone"`
	Page  int    `form:"page,default=1"`
	Size  int    `form:"size,default=10"`
}

// ContactResponse adalah data contact yang dikembalikan ke client.
type ContactResponse struct {
	ID        int    `json:"id"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name,omitempty"`
	Email     string `json:"email,omitempty"`
	Phone     string `json:"phone,omitempty"`
}

// PageMetadata adalah metadata paginasi.
type PageMetadata struct {
	Page      int `json:"page"`
	TotalPage int `json:"total_page"`
	TotalItem int `json:"total_item"`
}

// ContactListResponse adalah response untuk list/search contacts dengan paginasi.
type ContactListResponse struct {
	Data   []ContactResponse `json:"data"`
	Paging PageMetadata      `json:"paging"`
}
