package labs

import (
    "context"
    "log"
    "strings"
)

func (s *Service) Collect(ctx context.Context, st Staff, id string) error {
    return s.change(ctx, `
        UPDATE lab_orders
        SET status = 'collected',
            collected_at = now(),
            handled_by = $2
        WHERE id::text = $1
        AND facility_id = $3
        AND status = 'ordered'`,
        id, st.ID, st.FacilityID)
}

func (s *Service) Result(
    ctx context.Context,
    st Staff,
    id string,
    req ResultRequest,
) error {
    var phone *string
    var test string

    err := s.db.QueryRow(ctx, `
        UPDATE lab_orders l
        SET status = 'resulted',
            summary = $4,
            result_values = $5,
            abnormal = $6,
            handled_by = $2,
            resulted_at = now()
        FROM patients p
        LEFT JOIN users u ON u.id = p.user_id
        WHERE p.id = l.patient_id
        AND l.id::text = $1
        AND l.facility_id = $3
        AND l.status IN ('ordered', 'collected')
        RETURNING COALESCE(u.phone, p.phone), l.test_name`,
        id, st.ID, st.FacilityID,
        strings.TrimSpace(req.Summary), req.Values, req.Abnormal,
    ).Scan(&phone, &test)

    if err != nil {
        return notFound(err)
    }

    if phone != nil {
        go s.textResult(*phone, test)
    }

    return nil
}

func (s *Service) textResult(phone, test string) {
    text := "Virelia: your " + test +
        " result is ready. Log in to view it."

    err := s.sms.SendSMS(context.Background(), phone, text)
    if err != nil {
        log.Printf("lab result sms failed: %v", err)
    }
}