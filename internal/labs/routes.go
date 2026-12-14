package labs

import (
    "github.com/gin-gonic/gin"

    "virelia/internal/audit"
    "virelia/internal/platform/httpx"
)

var statusFor = map[error]int{
    ErrNoPatient:   404,
    ErrNotTreating: 403,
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
    d := r.Group("/doctor", guards...)

    d.POST("/labs", func(c *gin.Context) {
        var req OrderRequest

        if !httpx.Bind(c, &req) {
            return
        }

        id, err := s.Order(c, staffOf(c), req)

        reply(c, 201, gin.H{"message": "lab test ordered", "id": id}, err)
    })

    d.GET("/patients/:id/labs", func(c *gin.Context) {
        list, patient, err := s.ForPatient(c, staffOf(c), c.Param("id"))

        if err == nil {
            e := audit.From(c, "labs.view")
            e.PatientID = patient
            a.Log(c, e)
        }

        reply(c, 200, gin.H{"labs": list}, err)
    })

    d.POST("/labs/:id/cancel", func(c *gin.Context) {
        err := s.Cancel(c, staffOf(c), c.Param("id"))

        reply(c, 200, gin.H{"message": "lab order cancelled"}, err)
    })
}

func DeskRoutes(
    r *gin.RouterGroup,
    s *Service,
    guards ...gin.HandlerFunc,
) {
    g := r.Group("/labs", guards...)

    g.GET("", func(c *gin.Context) {
        list, err := s.Queue(c, staffOf(c), c.Query("status"))

        reply(c, 200, gin.H{"labs": list}, err)
    })

    g.POST("/:id/collect", func(c *gin.Context) {
        err := s.Collect(c, staffOf(c), c.Param("id"))

        reply(c, 200, gin.H{"message": "sample collected"}, err)
    })

    g.POST("/:id/result", func(c *gin.Context) {
        var req ResultRequest

        if !httpx.Bind(c, &req) {
            return
        }

        err := s.Result(c, staffOf(c), c.Param("id"), req)

        reply(c, 200, gin.H{"message": "result saved"}, err)
    })
}

func PatientRoutes(
    r *gin.RouterGroup,
    s *Service,
    guards ...gin.HandlerFunc,
) {
    m := r.Group("/me", guards...)

    m.GET("/labs", func(c *gin.Context) {
        list, err := s.Mine(c, c.GetString("user_id"))

        reply(c, 200, gin.H{"labs": list}, err)
    })
}