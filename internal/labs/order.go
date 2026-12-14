package labs

import (
    "context"
    "strings"
)

func (s *Service) Order(
    ctx context.Context,
    d Staff,
    req OrderRequest,
) (string, error) {
    patient, err := s.treated(ctx, d, req.PatientNetworkID)
    if err != nil {
        return "", err
    }

    var id string

    err = s.db.QueryRow(ctx, `
        INSERT INTO lab_orders (
          patient_id, doctor_id, facility_id,
          appointment_id, test_name, urgency, notes
        )
        VALUES (
          $1, $2, $3, NULLIF($4, '')::uuid,
          $5, $6, NULLIF($7, '')
        )
        RETURNING id`,
        patient, d.ID, d.FacilityID, req.AppointmentID,
        strings.TrimSpace(req.TestName), req.Urgency,
        strings.TrimSpace(req.Notes),
    ).Scan(&id)

    return id, err
}

func (s *Service) Cancel(ctx context.Context, d Staff, id string) error {
    return s.change(ctx, `
        UPDATE lab_orders SET status = 'cancelled'
        WHERE id::text = $1
        AND doctor_id = $2
        AND status IN ('ordered', 'collected')`,
        id, d.ID)
}