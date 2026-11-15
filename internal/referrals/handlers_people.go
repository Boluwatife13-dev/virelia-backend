package referrals

import (
	"github.com/gin-gonic/gin"

	"virelia/internal/platform/httpx"
)

func (h handlers) create(c *gin.Context) {
	var req CreateRequest
	if !httpx.Bind(c, &req) {
		return
	}

	doctor := c.GetString("user_id")
	facility := c.GetString("facility_id")

	id, err := h.s.Create(c, doctor, facility, req)

	data := gin.H{
		"message": "waiting for the patient's consent",
		"id":      id,
	}
	httpx.Respond(c, 201, data, err, statusFor)
}

func (h handlers) cancel(c *gin.Context) {
	doctor := c.GetString("user_id")

	err := h.s.Cancel(c, doctor, c.Param("id"))

	reply(c, "referral cancelled", err)
}

func (h handlers) myAnswer(c *gin.Context) {
	var req AnswerRequest
	if !httpx.Bind(c, &req) {
		return
	}

	me := c.GetString("user_id")

	err := h.s.AnswerInApp(c, me, c.Param("id"), req)

	reply(c, "answer saved", err)
}

func (h handlers) withdraw(c *gin.Context) {
	me := c.GetString("user_id")

	err := h.s.Withdraw(c, me, c.Param("id"))

	reply(c, "consent withdrawn", err)
}

func (h handlers) deskAnswer(c *gin.Context) {
	var req DeskAnswerRequest
	if !httpx.Bind(c, &req) {
		return
	}

	staff := c.GetString("user_id")
	facility := c.GetString("facility_id")

	err := h.s.AnswerAtDesk(c, staff, facility, c.Param("id"), req)

	reply(c, "consent recorded", err)
}
