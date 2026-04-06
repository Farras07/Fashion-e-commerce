package handlers

import (
	"ecommerce/internal/application/services"
	"ecommerce/internal/domain/entities"
	"ecommerce/internal/presentation/http"
	"ecommerce/pkg/utils/hashing"
	"ecommerce/pkg/utils/response"
	"fmt"
	"log"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

// UserHandler handles user-related HTTP requests
type UserHandler struct {
	userService  *services.UserService
	storeService *services.StoreService
}

// NewUserHandler creates a new UserHandler
func NewUserHandler(userService *services.UserService, storeService *services.StoreService) *UserHandler {
	return &UserHandler{
		userService:  userService,
		storeService: storeService,
	}
}

// CreateUser handles user creation
func (h *UserHandler) CreateUser(c *gin.Context) {
	var req http.CreateUserRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request data: "+err.Error())
		log.Println("Create User Failed (Bad Request): ", err)
		return
	}

	// Generate unique user ID
	userUUID := strings.ReplaceAll(uuid.New().String(), "-", "")
	userID := fmt.Sprintf("user-%s", userUUID)

	// Hash password
	passHash, err := hashing.HashPassword(req.Password)
	if err != nil {
		response.InternalServerError(c, "Failed to create user: "+err.Error())
		log.Println("Create User Failed (Internal Server Error): ", err)
		return
	}

	// Create user
	user, err := h.userService.CreateUser(&entities.User{
		Id:       userID,
		Name:     req.Name,
		Email:    req.Email,
		Password: passHash,
	})

	if err == gorm.ErrDuplicatedKey {
		log.Println("Create User Failed (Bad Request): ", err)
		response.BadRequest(c, "Failed to create user: "+err.Error())
		return
	}

	if user == nil {
		log.Println("Create User Failed (Internal Server Error)")
		response.InternalServerError(c, "Failed to create user")
		return
	}

	response.Created(c, "User created successfully", gin.H{
		"id": userID,
	})
}

// GetUserById handles fetching a user by ID
func (h *UserHandler) GetUserById(c *gin.Context) {
	userId := c.GetString("userId")
	if userId == "" {
		response.Unauthorized(c, "Unauthorized: user ID not found in token")
		return
	}

	user, err := h.userService.GetUserById(userId)
	if err == gorm.ErrRecordNotFound {
		response.NotFound(c, "User not found")
		return
	}
	if err != nil {
		log.Println("Get User Failed (Internal Server Error): ", err)
		response.InternalServerError(c, "Failed to retrieve user")
		return
	}

	// Build base response
	data := gin.H{
		"id":    user.Id,
		"name":  user.Name,
		"email": user.Email,
	}

	// Only add store if user has one
	store, err := h.storeService.GetStoreByOwnerId(userId)
	if err != nil && err != gorm.ErrRecordNotFound {
		log.Println("Get User Store Failed: ", err)
		response.InternalServerError(c, "Failed to retrieve user store")
		return
	}

	if store != nil {
		data["store"] = gin.H{
			"id":          store.Id,
			"name":        store.StoreName,
			"description": store.Description,
		}
	}

	response.Ok(c, "User retrieved successfully", data)
}
