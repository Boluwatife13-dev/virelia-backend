package facilities

import (
	"github.com/gin-gonic/gin"

	"virelia/internal/platform/httpx"
)

func Routes(
	r *gin.RouterGroup,
	s *Service,
	guards ...gin.HandlerFunc,
) {
	r.POST("/facilities/apply", func(c *gin.Context) {
		var req ApplyRequest

		if !httpx.Bind(c, &req) {
			return
		}

		f, err := s.Apply(c, req)

		code := ""
		if f != nil {
			code = f.TrackingCode
		}

		data := gin.H{
			"message":       "application received",
			"tracking_code": code,
		}

		httpx.Respond(c, 201, data, err, nil)
	})

	trackingRoutes(r, s)

	p := r.Group("/platform/facilities", guards...)

	documentRoutes(p, s)
	resendRoutes(p, s)

	p.GET("", func(c *gin.Context) {
		list, err := s.List(c, c.Query("status"))

		data := gin.H{"facilities": list}

		httpx.Respond(c, 200, data, err, nil)
	})

	p.POST("/:id/approve", func(c *gin.Context) {
		id := c.Param("id")
		me := c.GetString("user_id")

		err := s.Approve(c, id, me)

		reply(c, 200, "approved, admin invited", err)
	})

	p.POST("/:id/reject", func(c *gin.Context) {
		var req RejectRequest

		if !httpx.Bind(c, &req) {
			return
		}

		id := c.Param("id")
		me := c.GetString("user_id")

		err := s.Reject(c, id, me, req.Reason)

		reply(c, 200, "rejected", err)
	})
}

func reply(c *gin.Context, status int, msg string, err error) {
	data := gin.H{"message": msg}

	httpx.Respond(c, status, data, err, nil)
}
