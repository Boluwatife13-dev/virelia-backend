package files

import (
	"github.com/gin-gonic/gin"

	"virelia/internal/audit"
	"virelia/internal/platform/httpx"
)

func DoctorRoutes(
	r *gin.RouterGroup,
	s *Service,
	a *audit.Service,
	guards ...gin.HandlerFunc,
) {
	g := r.Group("/doctor", guards...)

	g.POST("/patients/:id/files", func(c *gin.Context) {
		u, err := readUpload(c)
		if err != nil {
			badUpload(c, err)
			return
		}

		d := doctorFrom(c)

		id, patient, err := s.UploadForPatient(c, d, c.Param("id"), u)
		logged(c, a, "file.add", patient, err)

		data := gin.H{"message": "file uploaded", "id": id}
		httpx.Respond(c, 201, data, err, statusFor)
	})

	g.GET("/patients/:id/files", func(c *gin.Context) {
		d := doctorFrom(c)

		list, patient, err := s.ForPatient(c, d, c.Param("id"))
		logged(c, a, "file.list", patient, err)

		httpx.Respond(c, 200, gin.H{"files": list}, err, statusFor)
	})

	g.GET("/files/:id", func(c *gin.Context) {
		d := doctorFrom(c)

		file, patient, err := s.DownloadAsDoctor(c, d, c.Param("id"))
		logged(c, a, "file.view", patient, err)

		if err != nil {
			httpx.Respond(c, 200, nil, err, statusFor)
			return
		}

		sendFile(c, file)
	})
}

func doctorFrom(c *gin.Context) Doctor {
	return Doctor{
		ID:         c.GetString("user_id"),
		FacilityID: c.GetString("facility_id"),
	}
}

func logged(
	c *gin.Context,
	a *audit.Service,
	action, patient string,
	err error,
) {
	if err != nil || patient == "" {
		return
	}

	e := audit.From(c, action)
	e.PatientID = patient
	e.TargetID = c.Param("id")

	a.Log(c, e)
}
