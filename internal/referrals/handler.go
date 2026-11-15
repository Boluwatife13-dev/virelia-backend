package referrals

import (
	"github.com/gin-gonic/gin"

	"virelia/internal/appointments"
	"virelia/internal/platform/httpx"
)

var statusFor = map[error]int{
	ErrNoPatient:    404,
	ErrNotFound:     404,
	ErrSameHospital: 400,
	ErrWrongPatient: 400,

	appointments.ErrNoDoctor:      404,
	appointments.ErrTaken:         409,
	appointments.ErrBadTime:       400,
	appointments.ErrOtherHospital: 403,
}

type handlers struct {
	s *Service
}

func (h handlers) list(c *gin.Context, filter, value string) {
	list, err := h.s.List(c, filter, value)

	data := gin.H{"referrals": list}
	httpx.Respond(c, 200, data, err, statusFor)
}

func reply(c *gin.Context, msg string, err error) {
	httpx.Respond(c, 200, gin.H{"message": msg}, err, statusFor)
}

func (h handlers) myList(c *gin.Context) {
	h.list(c, mine, c.GetString("user_id"))
}

func (h handlers) doctorList(c *gin.Context) {
	h.list(c, byDoctor, c.GetString("user_id"))
}

func (h handlers) deskList(c *gin.Context) {
	h.list(c, waitingForPatient, c.GetString("facility_id"))
}

func (h handlers) outgoing(c *gin.Context) {
	h.list(c, waitingToSend, c.GetString("facility_id"))
}

func (h handlers) incoming(c *gin.Context) {
	h.list(c, waitingToAccept, c.GetString("facility_id"))
}
