package middleware

import (
	"log"
	"runtime/debug"

	"github.com/gin-gonic/gin"

	"virelia/internal/platform/httpx"
)

func Recover() gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if r := recover(); r != nil {
				log.Printf("panic on %s %s: %v\n%s",
					c.Request.Method, c.Request.URL.Path,
					r, debug.Stack())

				httpx.Fail(c, httpx.ErrServer, nil)
			}
		}()

		c.Next()
	}
}
