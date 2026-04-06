package request

type CreateStoreRequest struct {
	Name string `json:"name" binding:"required"`
	Description string `json:"description" binding:"max=500"`
}