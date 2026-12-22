package directory

import (
    "strconv"

    "github.com/gin-gonic/gin"

    "virelia/internal/platform/httpx"
)

func Routes(
    r *gin.RouterGroup,
    s *Service,
    doctorGuards ...gin.HandlerFunc,
) {
    r.GET("/doctors", func(c *gin.Context) {
        facility, err := s.scope(c)
        if err != nil {
            httpx.Respond(c, 200, nil, err, nil)
            return
        }

        q := Search{
            Specialty:  c.Query("specialty"),
            State:      c.Query("state"),
            FacilityID: facility,
            Name:       c.Query("name"),
        }

        q.MaxFee, _ = strconv.Atoi(c.Query("max_fee"))

        list, err := s.Search(c, q)

        httpx.Respond(c, 200, gin.H{"doctors": list}, err, nil)
    })

    r.GET("/doctors/:id/hours", func(c *gin.Context) {
        hours, err := s.Hours(c, c.Param("id"))

        httpx.Respond(c, 200, gin.H{"hours": hours}, err, nil)
    })

    d := r.Group("/doctor", doctorGuards...)

    d.POST("/profile", func(c *gin.Context) {
        var req ProfileRequest

        if !httpx.Bind(c, &req) {
            return
        }

        err := s.SaveProfile(c, c.GetString("user_id"), req)

        reply(c, "profile saved", err)
    })

    d.POST("/hours", func(c *gin.Context) {
        var req HoursRequest

        if !httpx.Bind(c, &req) {
            return
        }

        err := s.SetHours(c, c.GetString("user_id"), req.Hours)

        reply(c, "working hours saved", err)
    })
}

func reply(c *gin.Context, msg string, err error) {
    httpx.Respond(c, 200, gin.H{"message": msg}, err, nil)
}