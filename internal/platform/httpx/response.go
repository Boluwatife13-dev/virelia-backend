package httpx

import (
	"errors"
	"log"

	"github.com/gin-gonic/gin"
	"github.com/jackc/pgx/v5/pgconn"
)

func Bind(c *gin.Context, req any) bool {
	err := c.ShouldBindJSON(req)
	if err != nil {
		c.JSON(400, gin.H{"error": err.Error()})
	}

	return err == nil
}

func Respond(
	c *gin.Context, status int, data any,
	err error, known map[error]int,
) {
	if err == nil {
		c.JSON(status, data)
		return
	}

	for e, code := range known {
		if errors.Is(err, e) {
			c.JSON(code, gin.H{"error": e.Error()})
			return
		}
	}

	var pgErr *pgconn.PgError

	if errors.As(err, &pgErr) && pgErr.Code == "22P02" {
		c.JSON(404, gin.H{"error": "not found"})
		return
	}

	log.Printf("%s %s failed: %v", c.Request.Method, c.Request.URL.Path, err)

	c.JSON(500, gin.H{"error": "something went wrong"})
}