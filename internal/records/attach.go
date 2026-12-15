package records

import (
	"context"

	"github.com/gin-gonic/gin"

	"virelia/internal/platform/httpx"
)

const attachLocal = `
	INSERT INTO consultation_records
		(appointment_id, entry_id, attached_by)
	SELECT a.id, e.id, $3
	FROM appointments a
	JOIN record_entries e
		ON e.patient_id = a.patient_id
		AND e.facility_id = a.facility_id
	WHERE a.id::text = $1
	AND a.facility_id = $2
	AND NOT EXISTS (
		SELECT 1 FROM record_entries c
		WHERE c.replaces_id = e.id
	)
	ON CONFLICT DO NOTHING`

func (s *Service) AttachLocal(
	ctx context.Context,
	appointmentID, facilityID, adminID string,
) (int64, error) {
	var found bool

	err := s.repo.db.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1 FROM appointments
			WHERE id::text = $1 AND facility_id = $2
		)`, appointmentID, facilityID,
	).Scan(&found)
	if err != nil {
		return 0, err
	}

	if !found {
		return 0, httpx.ErrRecordNotFound
	}

	tag, err := s.repo.db.Exec(ctx, attachLocal,
		appointmentID, facilityID, adminID)

	return tag.RowsAffected(), err
}

func AdminRoutes(
	r *gin.RouterGroup,
	s *Service,
	guards ...gin.HandlerFunc,
) {
	g := r.Group("/hospital", guards...)

	g.POST("/appointments/:id/attach-records", func(c *gin.Context) {
		n, err := s.AttachLocal(c,
			c.Param("id"),
			c.GetString("facility_id"),
			c.GetString("user_id"),
		)

		data := gin.H{"message": "records attached", "attached": n}

		httpx.Respond(c, 200, data, err, nil)
	})
}
