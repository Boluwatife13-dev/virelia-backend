package files

import (
	"github.com/gin-gonic/gin"

	"virelia/internal/platform/httpx"
)

func PatientRoutes(
	r *gin.RouterGroup,
	s *Service,
	guards ...gin.HandlerFunc,
) {
	m := r.Group("/me/files", guards...)

	m.POST("", func(c *gin.Context) {
		u, err := readUpload(c)
		if err != nil {
			badUpload(c, err)
			return
		}

		id, err := s.UploadMine(c, c.GetString("user_id"), u)

		data := gin.H{"message": "file uploaded", "id": id}
		httpx.Respond(c, 201, data, err, nil)
	})

	m.GET("", func(c *gin.Context) {
		list, err := s.Mine(c, c.GetString("user_id"))

		httpx.Respond(c, 200, gin.H{"files": list}, err, nil)
	})

	m.GET("/:id", func(c *gin.Context) {
		me := c.GetString("user_id")

		file, err := s.DownloadMine(c, me, c.Param("id"))
		if err != nil {
			httpx.Respond(c, 200, nil, err, nil)
			return
		}

		sendFile(c, file)
	})

	m.POST("/:id/delete", func(c *gin.Context) {
		me := c.GetString("user_id")

		err := s.DeleteMine(c, me, c.Param("id"))

		data := gin.H{"message": "file removed"}
		httpx.Respond(c, 200, data, err, nil)
	})
}

func badUpload(c *gin.Context, err error) {
	httpx.FailOr(c, err, httpx.ErrFileForm)
}
