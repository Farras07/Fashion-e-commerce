package middleware

import (
	"ecommerce/pkg/utils/jwt"
	"ecommerce/pkg/utils/response"
	"strings"

	"github.com/gin-gonic/gin"
)

// AuthMiddleware validates JWT token and extracts user claims
func AuthMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			response.Unauthorized(c, "Authorization header is required")
			c.Abort()
			return
		}

		// header format: "Bearer <token>"
		parts := strings.Split(authHeader, " ")
		if len(parts) != 2 || parts[0] != "Bearer" {
			response.Unauthorized(c, "Invalid authorization format")
			c.Abort()
			return
		}

		claims, err := jwt.ValidateToken(parts[1])
		if err != nil {
			response.Unauthorized(c, "Invalid or expired token")
			c.Abort()
			return
		}

		// save claims to context so handlers can access it
		c.Set("userId", claims.UserId)
		c.Set("email", claims.Email)
		c.Next()
	}
}
