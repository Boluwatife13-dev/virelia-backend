package manage

import (
    "context"
    "errors"
    "strings"
    "time"

    "github.com/gin-gonic/gin"

    "virelia/internal/platform/httpx"
)

var (
    ErrNoWalkIn = errors.New("walk-in patient not found at your hospital or already has an online account")
    ErrBadBirth = errors.New("date of birth cannot be in the future")
)

var walkInCodes = map[error]int{
    ErrNoWalkIn: 404,
    ErrBadBirth: 400,
}

type WalkInUpdate struct {
    FirstName      string `json:"first_name" binding:"required,max=100"`
    LastName       string `json:"last_name" binding:"required,max=100"`
    DateOfBirth    string `json:"date_of_birth" binding:"required,datetime=2006-01-02"`
    Sex            string `json:"sex" binding:"required,oneof=male female"`
    Phone          string `json:"phone" binding:"omitempty,e164"`
    State          string `json:"state" binding:"max=50"`
    Address        string `json:"address" binding:"max=255"`
    EmergencyName  string `json:"emergency_contact_name" binding:"max=100"`
    EmergencyPhone string `json:"emergency_contact_phone" binding:"omitempty,e164"`
}

func (s *Service) UpdateWalkIn(
    ctx context.Context,
    patientID, facilityID string,
    req WalkInUpdate,
) error {
    birth, _ := time.Parse(time.DateOnly, req.DateOfBirth)

    if birth.After(time.Now()) {
        return ErrBadBirth
    }

    return s.change(ctx, ErrNoWalkIn, `
        UPDATE patients
        SET first_name = $3,
            last_name = $4,
            date_of_birth = $5::date,
            sex = $6,
            phone = NULLIF($7, ''),
            state = NULLIF($8, ''),
            address = NULLIF($9, ''),
            emergency_contact_name = NULLIF($10, ''),
            emergency_contact_phone = NULLIF($11, ''),
            updated_at = now()
        WHERE id::text = $1
        AND registered_facility_id = $2
        AND user_id IS NULL`,
        patientID, facilityID,
        strings.TrimSpace(req.FirstName),
        strings.TrimSpace(req.LastName),
        req.DateOfBirth, req.Sex, req.Phone,
        strings.TrimSpace(req.State),
        strings.TrimSpace(req.Address),
        strings.TrimSpace(req.EmergencyName),
        req.EmergencyPhone)
}

func walkInRoutes(r *gin.RouterGroup, s *Service, g Guards) {
    p := r.Group("/patients", g.Login, g.Desk)

    p.POST("/:id/update", func(c *gin.Context) {
        var req WalkInUpdate

        if !httpx.Bind(c, &req) {
            return
        }

        err := s.UpdateWalkIn(c,
            c.Param("id"), c.GetString("facility_id"), req)

        reply(c, walkInCodes, 200,
            gin.H{"message": "patient details updated"}, err)
    })
}