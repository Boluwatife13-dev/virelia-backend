package prescriptions

import (
    "strings"

    "github.com/gin-gonic/gin"
    "github.com/jackc/pgx/v5"
)

const deskQuery = `
    SELECT p.id, p.status,
           st.first_name || ' ' || st.last_name,
           f.name, p.notes, p.ends_on,
           p.created_at, p.dispensed_at,
           COALESCE((
             SELECT json_agg(json_build_object(
               'drug_name', i.drug_name,
               'dose', i.dose,
               'frequency', i.frequency,
               'duration_days', i.duration_days,
               'instructions', i.instructions
             ))
             FROM prescription_items i
             WHERE i.prescription_id = p.id
           ), '[]')
    FROM prescriptions p
    JOIN patients pt ON pt.id = p.patient_id
    JOIN staff st ON st.user_id = p.doctor_id
    JOIN facilities f ON f.id = p.facility_id
    WHERE pt.network_id = $1
    AND p.facility_id = $2
    AND p.status = 'active'
    ORDER BY p.created_at DESC
    LIMIT 50`

func DeskList(
    r *gin.RouterGroup,
    s *Service,
    guards ...gin.HandlerFunc,
) {
    g := r.Group("/prescriptions", guards...)

    g.GET("", func(c *gin.Context) {
        id := strings.ToUpper(strings.TrimSpace(c.Query("network_id")))

        rows, _ := s.db.Query(c, deskQuery, id, c.GetString("facility_id"))
        list, err := pgx.CollectRows(rows, pgx.RowToStructByPos[Prescription])

        respond(c, 200, gin.H{"prescriptions": list}, err)
    })
}