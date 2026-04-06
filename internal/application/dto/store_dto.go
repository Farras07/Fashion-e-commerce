package dto

// CreateStoreRequest DTO for store creation
type CreateStoreRequest struct {
	Name        string `json:"name" binding:"required"`
	Description string `json:"description" binding:"max=500"`
}

// SafeStore DTO for safe store response
type SafeStore struct {
	Id          string `json:"id"`
	StoreName        string `json:"store_name"`
	Description string `json:"description"`
}
