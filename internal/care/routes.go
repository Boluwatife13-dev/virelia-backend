package care

import (
    "time"

    "github.com/gin-gonic/gin"

    "virelia/internal/audit"
    "virelia/internal/platform/httpx"
)

var statusFor = map[error]int{
    ErrNoPatient:   404,
    ErrNotTreating: 403,
    ErrNotRatable:  404,
    ErrRated:       409,
    ErrNoEntry:     404,
    ErrOpenDispute: 409,
    ErrNotFound:    404,
}

func staffOf(c *gin.Context) Staff {
    return Staff{
        ID:         c.GetString("user_id"),
        FacilityID: c.GetString("facility_id"),
    }
}

func reply(c *gin.Context, status int, data any, err error) {
    httpx.Respond(c, status, data, err, statusFor)
}

func DoctorRoutes(
    r *gin.RouterGroup,
    s *Service,
    a *audit.Service,
    guards ...gin.HandlerFunc,
) {
    d := r.Group("/doctor/patients/:id", guards...)

    d.POST("/immunisations", func(c *gin.Context) {
        var req ImmunisationRequest

        if !httpx.Bind(c, &req) {
            return
        }

        id, err := s.AddImmunisation(c, staffOf(c), c.Param("id"), req)

        reply(c, 201, gin.H{"message": "immunisation recorded", "id": id}, err)
    })

    d.GET("/immunisations", func(c *gin.Context) {
        list, patient, err := s.ImmunisationsFor(c, staffOf(c), c.Param("id"))

        if err == nil {
            e := audit.From(c, "immunisations.view")
            e.PatientID = patient
            a.Log(c, e)
        }

        reply(c, 200, gin.H{"immunisations": list}, err)
    })
}

func PatientRoutes(
    r *gin.RouterGroup,
    s *Service,
    guards ...gin.HandlerFunc,
) {
    m := r.Group("/me", guards...)

    m.GET("/immunisations", func(c *gin.Context) {
        list, err := s.MyImmunisations(c, c.GetString("user_id"))

        reply(c, 200, gin.H{"immunisations": list}, err)
    })

    m.POST("/appointments/:id/rating", func(c *gin.Context) {
        var req RatingRequest

        if !httpx.Bind(c, &req) {
            return
        }

        err := s.Rate(c, c.GetString("user_id"), c.Param("id"), req)

        reply(c, 201, gin.H{"message": "thanks for rating your visit"}, err)
    })

    m.POST("/records/:id/dispute", func(c *gin.Context) {
        var req DisputeRequest

        if !httpx.Bind(c, &req) {
            return
        }

        id, err := s.Dispute(c, c.GetString("user_id"), c.Param("id"), req)

        reply(c, 201, gin.H{"message": "dispute sent", "id": id}, err)
    })

    m.GET("/disputes", func(c *gin.Context) {
        list, err := s.MyDisputes(c, c.GetString("user_id"))

        reply(c, 200, gin.H{"disputes": list}, err)
    })

    m.GET("/export", func(c *gin.Context) {
        data, err := s.Export(c, c.GetString("user_id"))

        if err == nil {
            name := "virelia-record-" +
                time.Now().Format("2006-01-02") + ".json"

            c.Header("Content-Disposition",
                `attachment; filename="`+name+`"`)
        }

        reply(c, 200, data, err)
    })
}

func HospitalRoutes(
    r *gin.RouterGroup,
    s *Service,
    guards ...gin.HandlerFunc,
) {
    h := r.Group("/hospital", guards...)

    h.GET("/ratings", func(c *gin.Context) {
        list, err := s.Ratings(c, c.GetString("facility_id"))

        reply(c, 200, gin.H{"ratings": list}, err)
    })

    h.GET("/disputes", func(c *gin.Context) {
        list, err := s.FacilityDisputes(c,
            c.GetString("facility_id"), c.Query("status"))

        reply(c, 200, gin.H{"disputes": list}, err)
    })

    h.POST("/disputes/:id/handle", func(c *gin.Context) {
        var req HandleRequest

        if !httpx.Bind(c, &req) {
            return
        }

        err := s.Handle(c, staffOf(c), c.Param("id"), req)

        reply(c, 200, gin.H{"message": "dispute " + req.Status}, err)
    })
}