package transfers

import (
	"github.com/gin-gonic/gin"

	"virelia/internal/platform/httpx"
)

var statusFor = map[error]int{
	ErrNoPatient: 404,
	ErrNotFound:  404,
}

func PatientRoutes(
	r *gin.RouterGroup,
	s *Service,
	guards ...gin.HandlerFunc,
) {
	m := r.Group("/me/transfers", guards...)

	m.GET("", func(c *gin.Context) {
		list, err := s.Mine(c, c.GetString("user_id"))

		send(c, list, err)
	})

	m.GET("/check", func(c *gin.Context) {
		me := c.GetString("user_id")
		out, err := s.Check(c, me, c.Query("facility_id"))

		httpx.Respond(c, 200, out, err, statusFor)
	})
}

func AdminRoutes(
	r *gin.RouterGroup,
	s *Service,
	guards ...gin.HandlerFunc,
) {
	a := r.Group("/transfers", guards...)

	a.GET("", func(c *gin.Context) {
		list, err := s.Incoming(c, c.GetString("facility_id"))

		send(c, list, err)
	})

	a.POST("/:id/send", func(c *gin.Context) {
		err := s.Send(c, c.Param("id"),
			c.GetString("facility_id"), c.GetString("user_id"))

		reply(c, "records sent", err)
	})

	a.POST("/:id/decline", func(c *gin.Context) {
		var req DeclineRequest

		if !httpx.Bind(c, &req) {
			return
		}

		err := s.Decline(c, c.Param("id"),
			c.GetString("facility_id"), c.GetString("user_id"),
			req.Reason)

		reply(c, "transfer declined", err)
	})
}

func send(c *gin.Context, list []Transfer, err error) {
	httpx.Respond(c, 200, gin.H{"transfers": list}, err, statusFor)
}

func reply(c *gin.Context, msg string, err error) {
	httpx.Respond(c, 200, gin.H{"message": msg}, err, statusFor)
}
