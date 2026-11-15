package referrals

import "github.com/gin-gonic/gin"

func Routes(
	r *gin.RouterGroup,
	s *Service,
	login, patient, doctor, desk, admin gin.HandlerFunc,
) {
	h := handlers{s}

	r.POST("/doctor/referrals", login, doctor, h.create)
	r.GET("/doctor/referrals", login, doctor, h.doctorList)
	r.POST("/doctor/referrals/:id/cancel", login, doctor, h.cancel)

	r.GET("/me/referrals", login, patient, h.myList)
	r.POST("/me/referrals/:id/consent", login, patient, h.myAnswer)
	r.POST("/me/referrals/:id/withdraw", login, patient, h.withdraw)

	r.GET("/desk/referrals", login, desk, h.deskList)
	r.POST("/desk/referrals/:id/consent", login, desk, h.deskAnswer)

	r.GET("/referrals/outgoing", login, admin, h.outgoing)
	r.POST("/referrals/:id/send", login, admin, h.send)

	r.GET("/referrals/incoming", login, admin, h.incoming)
	r.POST("/referrals/:id/accept", login, admin, h.accept)
	r.POST("/referrals/:id/decline", login, admin, h.decline)
}
