package http

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// Response represents a standard API response
type Response struct {
	Status  string      `json:"status"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
}

// sendJSON sends a JSON response with the specified status code
func sendJSON(c *gin.Context, code int, status, message string, data interface{}) {
	res := Response{
		Status:  status,
		Message: message,
	}
	if data != nil {
		res.Data = data
	}

	c.JSON(code, res)
}

// Ok sends a 200 OK response
func Ok(c *gin.Context, message string, data interface{}) {
	sendJSON(c, http.StatusOK, "success", message, data)
}

// Created sends a 201 Created response
func Created(c *gin.Context, message string, data interface{}) {
	sendJSON(c, http.StatusCreated, "success", message, data)
}

// BadRequest sends a 400 Bad Request response
func BadRequest(c *gin.Context, message string) {
	sendJSON(c, http.StatusBadRequest, "error", message, nil)
}

// NotFound sends a 404 Not Found response
func NotFound(c *gin.Context, message string) {
	sendJSON(c, http.StatusNotFound, "error", message, nil)
}

// Unauthorized sends a 401 Unauthorized response
func Unauthorized(c *gin.Context, message string) {
	sendJSON(c, http.StatusUnauthorized, "error", message, nil)
}

// InternalServerError sends a 500 Internal Server Error response
func InternalServerError(c *gin.Context, message string) {
	sendJSON(c, http.StatusInternalServerError, "error", message, nil)
}
