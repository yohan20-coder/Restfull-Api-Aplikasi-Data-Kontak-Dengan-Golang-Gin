package model

// Address adalah model tabel addresses di database.
type Address struct {
	ID         int    `json:"id"`
	ContactID  int    `json:"-"`
	Street     string `json:"street,omitempty"`
	City       string `json:"city,omitempty"`
	Province   string `json:"province,omitempty"`
	Country    string `json:"country"`
	PostalCode string `json:"postal_code,omitempty"`
}

// CreateAddressRequest adalah request body untuk membuat address baru.
type CreateAddressRequest struct {
	Street     string `json:"street"      binding:"omitempty,max=200"`
	City       string `json:"city"        binding:"omitempty,max=100"`
	Province   string `json:"province"    binding:"omitempty,max=100"`
	Country    string `json:"country"     binding:"required,min=1,max=100"`
	PostalCode string `json:"postal_code" binding:"omitempty,max=10"`
}

// UpdateAddressRequest adalah request body untuk update address.
type UpdateAddressRequest struct {
	Street     string `json:"street"      binding:"omitempty,max=200"`
	City       string `json:"city"        binding:"omitempty,max=100"`
	Province   string `json:"province"    binding:"omitempty,max=100"`
	Country    string `json:"country"     binding:"required,min=1,max=100"`
	PostalCode string `json:"postal_code" binding:"omitempty,max=10"`
}

// AddressResponse adalah data address yang dikembalikan ke client.
type AddressResponse struct {
	ID         int    `json:"id"`
	Street     string `json:"street,omitempty"`
	City       string `json:"city,omitempty"`
	Province   string `json:"province,omitempty"`
	Country    string `json:"country"`
	PostalCode string `json:"postal_code,omitempty"`
}
