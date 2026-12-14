package manage

import (
    "context"
    "errors"
    "strings"
    "time"

    "github.com/gin-gonic/gin"
    "github.com/jackc/pgx/v5"

    "virelia/internal/platform/httpx"
)

var profileCodes = map[error]int{
    ErrNoFacility: 404,
}

type HospitalProfile struct {
    Name             string    `json:"name"`
    Type             string    `json:"type"`
    FacilityCode     *string   `json:"facility_code"`
    LicenceNumber    string    `json:"licence_number"`
    LicenceExpiresAt time.Time `json:"licence_expires_at"`
    State            string    `json:"state"`
    Address          string    `json:"address"`
    Email            string    `json:"email"`
    Phone            string    `json:"phone"`
    DirectorName     *string   `json:"director_name"`
    DirectorPhone    *string   `json:"director_phone"`
    Status           string    `json:"status"`
}

type HospitalUpdate struct {
    LicenceNumber    string `json:"licence_number" binding:"required,max=50"`
    LicenceExpiresAt string `json:"licence_expires_at" binding:"required,datetime=2006-01-02"`
    Address          string `json:"address" binding:"required,max=255"`
    Email            string `json:"email" binding:"required,email"`
    Phone            string `json:"phone" binding:"required,e164"`
    DirectorName     string `json:"director_name" binding:"required,max=200"`
    DirectorPhone    string `json:"director_phone" binding:"required,e164"`
}

func (s *Service) Hospital(
    ctx context.Context,
    facilityID string,
) (HospitalProfile, error) {
    var h HospitalProfile

    err := s.db.QueryRow(ctx, `
        SELECT name, facility_type, facility_code,
               licence_number, licence_expires_at,
               state, address, email, phone,
               director_name, director_phone, status
        FROM facilities
        WHERE id::text = $1`, facilityID,
    ).Scan(
        &h.Name, &h.Type, &h.FacilityCode,
        &h.LicenceNumber, &h.LicenceExpiresAt,
        &h.State, &h.Address, &h.Email, &h.Phone,
        &h.DirectorName, &h.DirectorPhone, &h.Status,
    )

    if errors.Is(err, pgx.ErrNoRows) {
        return h, ErrNoFacility
    }

    return h, err
}

func (s *Service) UpdateHospital(
    ctx context.Context,
    facilityID string,
    req HospitalUpdate,
) error {
    return s.change(ctx, ErrNoFacility, `
        UPDATE facilities
        SET licence_number = $2,
            licence_expires_at = $3::date,
            address = $4,
            email = $5,
            phone = $6,
            director_name = $7,
            director_phone = $8,
            updated_at = now()
        WHERE id::text = $1
        AND status = 'approved'`,
        facilityID,
        strings.TrimSpace(req.LicenceNumber),
        req.LicenceExpiresAt,
        strings.TrimSpace(req.Address),
        strings.ToLower(strings.TrimSpace(req.Email)),
        req.Phone,
        strings.TrimSpace(req.DirectorName),
        req.DirectorPhone)
}

func profileRoutes(r *gin.RouterGroup, s *Service, g Guards) {
    h := r.Group("/hospital", g.Login, g.Hospital)

    h.GET("/profile", func(c *gin.Context) {
        p, err := s.Hospital(c, c.GetString("facility_id"))

        reply(c, profileCodes, 200, gin.H{"hospital": p}, err)
    })

    h.POST("/profile", func(c *gin.Context) {
        var req HospitalUpdate

        if !httpx.Bind(c, &req) {
            return
        }

        err := s.UpdateHospital(c, c.GetString("facility_id"), req)

        reply(c, profileCodes, 200,
            gin.H{"message": "hospital details updated"}, err)
    })
}