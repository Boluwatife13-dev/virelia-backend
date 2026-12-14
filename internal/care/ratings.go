package care

import (
    "context"
    "errors"
    "strings"

    "github.com/jackc/pgx/v5"
)

func (s *Service) Rate(
    ctx context.Context,
    userID, appointmentID string,
    req RatingRequest,
) error {
    patient, err := s.patientID(ctx, "user_id", userID)
    if err != nil {
        return err
    }

    var id string

    err = s.db.QueryRow(ctx, `
        INSERT INTO visit_ratings (
          appointment_id, patient_id, doctor_id,
          facility_id, stars, comment
        )
        SELECT a.id, a.patient_id, a.doctor_id,
               a.facility_id, $3, NULLIF($4, '')
        FROM appointments a
        WHERE a.id::text = $1
        AND a.patient_id = $2
        AND a.status = 'completed'
        RETURNING id`,
        appointmentID, patient, req.Stars,
        strings.TrimSpace(req.Comment),
    ).Scan(&id)

    switch {
    case errors.Is(err, pgx.ErrNoRows):
        return ErrNotRatable
    case duplicate(err):
        return ErrRated
    }

    return err
}

func (s *Service) Ratings(
    ctx context.Context,
    facilityID string,
) ([]DoctorRating, error) {
    rows, _ := s.db.Query(ctx, `
        SELECT st.user_id,
               st.first_name || ' ' || st.last_name,
               ROUND(AVG(r.stars), 1)::float8,
               COUNT(*)
        FROM visit_ratings r
        JOIN staff st ON st.user_id = r.doctor_id
        WHERE r.facility_id = $1
        GROUP BY st.user_id, st.first_name, st.last_name
        ORDER BY 3 DESC`, facilityID)

    return pgx.CollectRows(rows, pgx.RowToStructByPos[DoctorRating])
}