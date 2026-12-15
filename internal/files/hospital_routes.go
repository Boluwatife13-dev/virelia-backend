package files

import (
	"context"
	"strings"

	"github.com/gin-gonic/gin"

	"virelia/internal/platform/httpx"
)

func (s *Service) UploadAsHospital(
	ctx context.Context,
	adminID, facilityID, networkID string,
	u Upload,
) (string, error) {
	networkID = strings.ToUpper(strings.TrimSpace(networkID))

	patient, err := s.repo.patientByNetwork(ctx, networkID)
	if err != nil {
		return "", err
	}

	var seen bool

	err = s.repo.db.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1 FROM appointments
			WHERE facility_id = $1 AND patient_id = $2
		)`, facilityID, patient,
	).Scan(&seen)
	if err != nil {
		return "", err
	}

	if !seen {
		return "", httpx.ErrFileNotAllowed
	}

	return s.save(ctx, newFile{
		patientID:  patient,
		uploadedBy: adminID,
		source:     "facility",
		facilityID: facilityID,
		Upload:     u,
	})
}

func HospitalRoutes(
	r *gin.RouterGroup,
	s *Service,
	guards ...gin.HandlerFunc,
) {
	g := r.Group("/hospital", guards...)

	g.POST("/patients/:id/files", func(c *gin.Context) {
		u, err := readUpload(c)
		if err != nil {
			badUpload(c, err)
			return
		}

		id, err := s.UploadAsHospital(c,
			c.GetString("user_id"),
			c.GetString("facility_id"),
			c.Param("id"),
			u,
		)

		data := gin.H{"message": "file uploaded", "id": id}

		httpx.Respond(c, 201, data, err, nil)
	})
}
