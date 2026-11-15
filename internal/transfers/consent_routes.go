package transfers

import "github.com/gin-gonic/gin"

// ConsentRoutes: a hospital asks, the patient
// answers in the app or at the front desk, and
// can later change their mind.
func ConsentRoutes(
	r *gin.RouterGroup,
	s *Service,
	login, patient, desk, admin gin.HandlerFunc,
) {
	h := consentHandlers{s}

	r.POST("/transfers", login, admin, h.ask)

	r.GET("/desk/transfers", login, desk, h.deskList)
	r.POST("/desk/transfers/:id/consent", login, desk, h.deskAnswer)

	r.POST("/me/transfers/:id/consent", login, patient, h.myAnswer)
	r.POST("/me/transfers/:id/withdraw", login, patient, h.withdraw)
}
