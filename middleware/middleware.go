package middleware

import (
	"net/http"
	"os"
	"strings"

	"github.com/aflahahamed/ecommerce/tokens"
	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

func Authentication() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("Cache-Control", "no-store")
		raw := c.GetHeader("token")
		if header := c.GetHeader("Authorization"); header != "" {
			parts := strings.Fields(header)
			raw = ""
			if len(parts) == 2 && strings.EqualFold(parts[0], "Bearer") {
				raw = parts[1]
			}
		}
		id, err := tokens.ValidateToken(raw)
		if err != nil {
			c.Header("WWW-Authenticate", "Bearer")
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "valid access token required"})
			return
		}
		c.Set("uid", id)
		c.Next()
	}
}

func UserID(c *gin.Context) primitive.ObjectID {
	return c.MustGet("uid").(primitive.ObjectID)
}

func RequireAdmin(c *gin.Context) {
	if UserID(c).Hex() != os.Getenv("ADMIN_USER_ID") {
		c.AbortWithStatusJSON(http.StatusForbidden, gin.H{"error": "administrator access required"})
		return
	}
	c.Next()
}
