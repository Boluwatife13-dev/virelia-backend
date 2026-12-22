package httpx

import "github.com/gin-gonic/gin"

func Bind(c *gin.Context, req any) bool {
	err := c.ShouldBindJSON(req)
	if err != nil {
		c.AbortWithStatusJSON(400, gin.H{"error": BindMessage(err)})
	}

	return err == nil
}

func Respond(
	c *gin.Context, status int, data any,
	err error, known map[error]int,
) {
	if err != nil {
		Fail(c, err, known)
		return
	}

	setCookies(c, data)

	c.JSON(status, data)
}
