package patients

import (
	"github.com/gin-gonic/gin"

	"virelia/internal/platform/httpx"
)

func Routes(
	r *gin.RouterGroup,
	s *Service,
	guards ...gin.HandlerFunc,
) {
	p := r.Group("/patients", guards...)

	p.POST("", func(c *gin.Context) {
		var req RegisterRequest

		if !httpx.Bind(c, &req) {
			return
		}

		me := c.GetString("user_id")
		facility := c.GetString("facility_id")

		id, err := s.Register(c, req, me, facility)

		data := gin.H{
			"message":    "patient registered",
			"network_id": id,
		}

		httpx.Respond(c, 201, data, err, nil)
	})

	p.GET("/search", func(c *gin.Context) {
		q := Search{
			Phone:     c.Query("phone"),
			NIN:       c.Query("nin"),
			NetworkID: c.Query("network_id"),
		}

		list, err := s.Find(c, q)

		data := gin.H{"patients": list}

		httpx.Respond(c, 200, data, err, nil)
	})

	p.POST("/:id/claim-code", func(c *gin.Context) {
		me := c.GetString("user_id")

		code, err := s.ClaimCode(c, c.Param("id"), me)

		data := gin.H{
			"code":             code,
			"expires_in_hours": claimHours,
			"message":          "give this code to the patient",
		}

		httpx.Respond(c, 201, data, err, nil)
	})
}
