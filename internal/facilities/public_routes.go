package facilities

import (
	"github.com/gin-gonic/gin"

	"virelia/internal/platform/httpx"
)

// PublicRoutes: anyone can open a hospital's page.
func PublicRoutes(r *gin.RouterGroup, s *Service) {
	listRoute(r, s)

	r.GET("/facilities/:id", func(c *gin.Context) {
		h, err := s.Public(c, c.Param("id"))

		httpx.Respond(c, 200, gin.H{"hospital": h}, err, nil)
	})
}
