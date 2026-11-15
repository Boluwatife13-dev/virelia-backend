package referrals

import (
	"github.com/gin-gonic/gin"

	"virelia/internal/platform/httpx"
)

func (h handlers) send(c *gin.Context) {
	var req SendRequest
	if !httpx.Bind(c, &req) {
		return
	}

	facility := c.GetString("facility_id")
	admin := c.GetString("user_id")

	err := h.s.Send(c, c.Param("id"), facility, admin, req)

	reply(c, "referral sent", err)
}

func (h handlers) accept(c *gin.Context) {
	var req AcceptRequest
	if !httpx.Bind(c, &req) {
		return
	}

	facility := c.GetString("facility_id")
	admin := c.GetString("user_id")

	id, err := h.s.Accept(c, c.Param("id"), facility, admin, req)

	data := gin.H{
		"message":        "referral accepted",
		"appointment_id": id,
	}
	httpx.Respond(c, 200, data, err, statusFor)
}

func (h handlers) decline(c *gin.Context) {
	var req DeclineRequest
	if !httpx.Bind(c, &req) {
		return
	}

	facility := c.GetString("facility_id")
	admin := c.GetString("user_id")

	err := h.s.Decline(c, c.Param("id"), facility, admin, req.Reason)

	reply(c, "referral declined", err)
}
