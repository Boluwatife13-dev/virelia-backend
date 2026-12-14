package prescriptions

import (
	"errors"

	"github.com/gin-gonic/gin"

	"virelia/internal/audit"
	"virelia/internal/platform/httpx"
)

var statusFor = map[error]int{
	ErrNoPatient:   404,
	ErrNotTreating: 403,
	ErrNotFound:    404,
	ErrDuplicate:   409,
}

func doctorOf(c *gin.Context) Doctor {
	return Doctor{
		ID:         c.GetString("user_id"),
		FacilityID: c.GetString("facility_id"),
	}
}

func respond(c *gin.Context, status int, data any, err error) {
	var allergy *AllergyError

	if errors.As(err, &allergy) {
		c.JSON(409, gin.H{
			"error":     allergy.Error(),
			"allergies": allergy.Matches,
		})
		return
	}

	httpx.Respond(c, status, data, err, statusFor)
}

func logView(c *gin.Context, a *audit.Service, action, patient string) {
	e := audit.From(c, action)
	e.PatientID = patient

	a.Log(c, e)
}

func DoctorRoutes(
	r *gin.RouterGroup,
	s *Service,
	a *audit.Service,
	guards ...gin.HandlerFunc,
) {
	d := r.Group("/doctor", guards...)

	d.POST("/patients/:id/allergies", func(c *gin.Context) {
		var req AllergyRequest

		if !httpx.Bind(c, &req) {
			return
		}

		id, err := s.AddAllergy(c, doctorOf(c), c.Param("id"), req)

		respond(c, 201, gin.H{"message": "allergy recorded", "id": id}, err)
	})

	d.GET("/patients/:id/allergies", func(c *gin.Context) {
		list, patient, err := s.AllergiesFor(c, doctorOf(c), c.Param("id"))

		if err == nil {
			logView(c, a, "allergies.view", patient)
		}

		respond(c, 200, gin.H{"allergies": list}, err)
	})

	d.POST("/prescriptions", func(c *gin.Context) {
		var req PrescribeRequest

		if !httpx.Bind(c, &req) {
			return
		}

		id, err := s.Prescribe(c, doctorOf(c), req)

		respond(c, 201, gin.H{"message": "prescription saved", "id": id}, err)
	})

	d.GET("/patients/:id/prescriptions", func(c *gin.Context) {
		list, patient, err := s.ForPatient(c, doctorOf(c), c.Param("id"))

		if err == nil {
			logView(c, a, "prescriptions.view", patient)
		}

		respond(c, 200, gin.H{"prescriptions": list}, err)
	})

	d.POST("/prescriptions/:id/cancel", func(c *gin.Context) {
		var req CancelRequest

		if !httpx.Bind(c, &req) {
			return
		}

		err := s.Cancel(c, doctorOf(c), c.Param("id"), req.Reason)

		respond(c, 200, gin.H{"message": "prescription cancelled"}, err)
	})
}

func DeskRoutes(
	r *gin.RouterGroup,
	s *Service,
	guards ...gin.HandlerFunc,
) {
	g := r.Group("/prescriptions", guards...)

	g.POST("/:id/dispense", func(c *gin.Context) {
		err := s.Dispense(c,
			c.Param("id"),
			c.GetString("user_id"),
			c.GetString("facility_id"),
		)

		respond(c, 200, gin.H{"message": "prescription dispensed"}, err)
	})
}

func PatientRoutes(
	r *gin.RouterGroup,
	s *Service,
	guards ...gin.HandlerFunc,
) {
	m := r.Group("/me", guards...)

	m.GET("/prescriptions", func(c *gin.Context) {
		list, err := s.Mine(c, c.GetString("user_id"))

		respond(c, 200, gin.H{"prescriptions": list}, err)
	})

	m.GET("/allergies", func(c *gin.Context) {
		list, err := s.MyAllergies(c, c.GetString("user_id"))

		respond(c, 200, gin.H{"allergies": list}, err)
	})
}