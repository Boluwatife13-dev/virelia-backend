package support

import (
	"github.com/gin-gonic/gin"

	"virelia/internal/platform/httpx"
)

func Routes(
	r *gin.RouterGroup,
	s *Service,
	guards ...gin.HandlerFunc,
) {
	p := r.Group("/platform", guards...)

	p.GET("/support/users", func(c *gin.Context) {
		list, err := s.Find(c, c.Query("q"))

		httpx.Respond(c, 200, gin.H{"users": list}, err, nil)
	})

	p.GET("/stats", func(c *gin.Context) {
		n, err := s.Network(c)

		httpx.Respond(c, 200, gin.H{"network": n}, err, nil)
	})

	p.GET("/stats/hospitals", func(c *gin.Context) {
		list, err := s.Hospitals(c)

		httpx.Respond(c, 200, gin.H{"hospitals": list}, err, nil)
	})
}
