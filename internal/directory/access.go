package directory

import (
    "context"

    "github.com/gin-gonic/gin"

    "virelia/internal/platform/httpx"
)

const linked = `
    WITH me AS (
        SELECT id FROM patients WHERE user_id = $1
    )
    SELECT
        EXISTS (
            SELECT 1 FROM patients p, me
            WHERE p.id = me.id
            AND p.registered_facility_id::text = $2
        )
        OR EXISTS (
            SELECT 1 FROM appointments a, me
            WHERE a.patient_id = me.id
            AND a.facility_id::text = $2
        )
        OR EXISTS (
            SELECT 1 FROM record_entries e, me
            WHERE e.patient_id = me.id
            AND e.facility_id::text = $2
        )
        OR EXISTS (
            SELECT 1 FROM transfers t, me
            WHERE t.patient_id = me.id
            AND t.requesting_facility_id::text = $2
            AND t.status NOT IN ('declined', 'withdrawn')
        )
        OR EXISTS (
            SELECT 1 FROM referrals f, me
            WHERE f.patient_id = me.id
            AND f.to_facility_id::text = $2
            AND f.status NOT IN ('declined', 'withdrawn', 'cancelled')
        )`

func (r *Repository) Linked(
    ctx context.Context,
    userID string,
    facilityID string,
) (bool, error) {
    var ok bool

    err := r.db.QueryRow(ctx, linked, userID, facilityID).Scan(&ok)

    return ok, err
}

func (s *Service) scope(c *gin.Context) (string, error) {
    switch c.GetString("role") {
    case "platform_admin":
        return c.Query("facility_id"), nil
    case "patient":
        return s.patientScope(c)
    }

    return c.GetString("facility_id"), nil
}

func (s *Service) patientScope(c *gin.Context) (string, error) {
    facility := c.Query("facility_id")
    if facility == "" {
        return "", httpx.ErrChooseHospital
    }

    ok, err := s.repo.Linked(c, c.GetString("user_id"), facility)
    if err != nil {
        return "", err
    }

    if !ok {
        return "", httpx.ErrNotYourHospital
    }

    return facility, nil
}