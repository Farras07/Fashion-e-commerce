package handlers

import (
	"ecommerce/internal/application/services"
	"ecommerce/internal/domain/entities"
	"ecommerce/internal/presentation/http"
	"ecommerce/pkg/utils/response"
	"fmt"
	"log"
	"strings"
	"ecommerce/pkg/utils/sanitizer"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

// StoreHandler handles store-related HTTP requests
type StoreHandler struct {
	storeService *services.StoreService
}

// NewStoreHandler creates a new StoreHandler
func NewStoreHandler(storeService *services.StoreService) *StoreHandler {
	return &StoreHandler{
		storeService: storeService,
	}
}

// CreateStore handles store creation
func (h *StoreHandler) CreateStore(c *gin.Context) {
	var req http.CreateStoreRequest
	ownerId := c.GetString("userId")

	if ownerId == "" {
		response.Unauthorized(c, "Unauthorized: You must be logged in to create a store")
		return
	}

	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request data: "+err.Error())
		log.Println("Create Store Failed (Bad Request): ", err)
		return
	}

	// Generate unique store ID
	storeUUID := strings.ReplaceAll(uuid.New().String(), "-", "")
	storeId := fmt.Sprintf("store-%s", storeUUID)

	// Create store
	store, err := h.storeService.CreateStore(&entities.Store{
		Id:          storeId,
		OwnerId:     ownerId,
		StoreName:   req.Name,
		Description: req.Description,
	})

	if err == gorm.ErrDuplicatedKey {
		log.Println("Create Store Failed (Bad Request): ", err)
		response.BadRequest(c, "Failed to create store: "+err.Error())
		return
	}

	if err != nil {
		log.Println("Create Store Failed (Internal Server Error): ", err)
		response.InternalServerError(c, "Failed to create store: "+err.Error())
		return
	}

	response.Created(c, "Store created successfully", gin.H{
		"id": store.Id,
	})
}

func (h *StoreHandler) GetStoresByStoreName(c *gin.Context) {
	storeName := sanitizer.SanitizeInput(c.Query("name"))
	log.Println("Get Store By Name Request: ", storeName)

	stores, err := h.storeService.GetStoresByStoreName(storeName)
	if err != nil {
		log.Println("Get Store Failed (Internal Server Error): ", err)
		response.InternalServerError(c, "Failed to retrieve : "+err.Error())
		return
	}
	if stores == nil {
		log.Println("Get Store Failed (Not Found): Store not found with name ", storeName)
		response.NotFound(c, "Store not found")
		return
	}

	log.Println("Get Store By Name Success: ", storeName)
	response.Ok(c, "Store retrieved successfully", stores)
}
