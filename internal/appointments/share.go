package appointments

import (
	"context"

	"github.com/gin-gonic/gin"

	"virelia/internal/platform/httpx"
)

type Sharer interface {
	ForBooking(
		ctx context.Context,
		userID, appointmentID string,
	) (int, error)
}

func bookMine(s *Service, sharer Sharer) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req BookRequest

		if !httpx.Bind(c, &req) {
			return
		}

		me := c.GetString("user_id")

		id, err := s.BookForMe(c, me, req)
		if err != nil || !req.ShareRecords {
			booked(c, id, err)
			return
		}

		asked, shareErr := sharer.ForBooking(c, me, id)

		c.JSON(201, gin.H{
			"message":           "appointment booked",
			"id":                id,
			"hospitals_asked":   asked,
			"sharing_succeeded": shareErr == nil,
		})
	}
}
