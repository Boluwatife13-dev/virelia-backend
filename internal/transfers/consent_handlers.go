package transfers

import (
	"github.com/gin-gonic/gin"

	"virelia/internal/platform/httpx"
)

var askStatus = map[error]int{
	ErrNotFound:     404,
	ErrNoRecords:    404,
	ErrSameHospital: 400,
}

type consentHandlers struct {
	s *Service
}

func (h consentHandlers) ask(c *gin.Context) {
	var req AskRequest
	if !httpx.Bind(c, &req) {
		return
	}

	facility := c.GetString("facility_id")
	admin := c.GetString("user_id")

	id, err := h.s.Ask(c, facility, admin, req)

	data := gin.H{
		"message": "waiting for the patient's consent",
		"id":      id,
	}
	httpx.Respond(c, 201, data, err, askStatus)
}

func (h consentHandlers) deskList(c *gin.Context) {
	facility := c.GetString("facility_id")

	list, err := h.s.AwaitingConsent(c, facility)

	send(c, list, err)
}

func (h consentHandlers) deskAnswer(c *gin.Context) {
	var req DeskAnswerRequest
	if !httpx.Bind(c, &req) {
		return
	}

	staff := c.GetString("user_id")
	facility := c.GetString("facility_id")

	err := h.s.AnswerAtDesk(c, staff, facility, c.Param("id"), req)

	reply(c, "consent recorded", err)
}

func (h consentHandlers) myAnswer(c *gin.Context) {
	var req AnswerRequest
	if !httpx.Bind(c, &req) {
		return
	}

	me := c.GetString("user_id")

	err := h.s.AnswerInApp(c, me, c.Param("id"), req)

	reply(c, "answer saved", err)
}

func (h consentHandlers) withdraw(c *gin.Context) {
	me := c.GetString("user_id")

	err := h.s.Withdraw(c, me, c.Param("id"))

	reply(c, "consent withdrawn", err)
}
