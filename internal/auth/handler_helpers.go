package auth

import (
	"github.com/gin-gonic/gin"

	"virelia/internal/platform/httpx"
)

func on[T any](
	status int,
	run func(*gin.Context, T) (any, error),
) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req T

		if !httpx.Bind(c, &req) {
			return
		}

		data, err := run(c, req)

		respond(c, status, data, err)
	}
}

func respond(
	c *gin.Context,
	status int,
	data any,
	err error,
) {
	httpx.Respond(c, status, data, err, nil)
}

func msg(text string) gin.H {
	return gin.H{"message": text}
}
