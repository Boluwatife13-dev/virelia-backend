package middleware

import (
	"slices"

	"github.com/gin-gonic/gin"

	"virelia/internal/platform/httpx"
)

func RequireRole(roles ...string) gin.HandlerFunc {
	return func(c *gin.Context) {
		if !slices.Contains(roles, c.GetString("role")) {
			httpx.Fail(c, httpx.ErrForbidden, nil)
			return
		}

		c.Next()
	}
}
