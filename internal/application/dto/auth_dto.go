package dto

// LoginRequest DTO for login
type LoginRequest struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=6,max=50"`
}

// LoginResponse DTO for login response
type LoginResponse struct {
	Token string `json:"token"`
}
