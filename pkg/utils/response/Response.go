package response

import (
	"net/http"
	"github.com/gin-gonic/gin"
)

func json(c *gin.Context, code int, status, message string, data any) {
	res := Response{
		Status:  status,
		Message: message,
	}
	if data != nil {
		res.Data = data
	}
	
	c.JSON(code, res)
}

func Ok(c *gin.Context, message string, data any) {
	json(c, http.StatusOK, "success", message, data)
}

func Created(c *gin.Context, message string, data any) {
	json(c, http.StatusCreated, "success", message, data)
}

func BadRequest(c *gin.Context, message string) {
	json(c, http.StatusBadRequest, "error", message, nil)
}
func NotFound(c *gin.Context, message string) {
	json(c, http.StatusNotFound, "error", message, nil)
}
func Unauthorized(c *gin.Context, message string) {
	json(c, http.StatusUnauthorized, "error", message, nil)
}

func InternalServerError(c *gin.Context, message string) {
	json(c, http.StatusInternalServerError, "error", message, nil)
}