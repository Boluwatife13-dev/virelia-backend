package middleware

import (
	"strings"

	"github.com/gin-gonic/gin"

	"virelia/internal/auth"
	"virelia/internal/platform/httpx"
)

func RequireLogin(secret string) gin.HandlerFunc {
	return func(c *gin.Context) {
		header := c.GetHeader("Authorization")
		token, _ := strings.CutPrefix(header, "Bearer ")

		claims, err := auth.ParseAccessToken(token, secret)
		if err != nil {
			httpx.Fail(c, httpx.ErrLoginRequired, nil)
			return
		}

		c.Set("user_id", claims.Subject)
		c.Set("role", claims.Role)
		c.Set("facility_id", claims.FacilityID)

		c.Next()
	}
}
