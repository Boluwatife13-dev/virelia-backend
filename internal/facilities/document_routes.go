package facilities

import (
	"io"
	"net/http"

	"github.com/gin-gonic/gin"

	"virelia/internal/platform/httpx"
)

var extensions = map[string]string{
	"application/pdf": ".pdf",
	"image/jpeg":      ".jpg",
	"image/png":       ".png",
}

var kinds = map[string]bool{
	"cac_certificate": true,
	"state_licence":   true,
}

func trackingRoutes(r *gin.RouterGroup, s *Service) {
	a := r.Group("/facility-applications/:code")

	a.GET("", func(c *gin.Context) {
		t, err := s.Track(c, c.Param("code"))

		httpx.Respond(c, 200, t, err, statusFor)
	})

	a.POST("/documents", func(c *gin.Context) {
		up, err := readUpload(c)
		if err == nil {
			err = s.AddDocument(c, c.Param("code"), up)
		}

		reply(c, 201, "document uploaded", err)
	})
}

func readUpload(c *gin.Context) (Upload, error) {
	kind := c.PostForm("kind")
	file, err := c.FormFile("file")

	if !kinds[kind] || err != nil || file.Size > maxDocBytes {
		return Upload{}, ErrBadDocument
	}

	f, err := file.Open()
	if err != nil {
		return Upload{}, ErrBadDocument
	}
	defer f.Close()

	data, err := io.ReadAll(io.LimitReader(f, maxDocBytes+1))
	if err != nil {
		return Upload{}, err
	}

	return Upload{
		Kind:     kind,
		FileName: file.Filename,
		MimeType: http.DetectContentType(data),
		Data:     data,
	}, nil
}

func documentRoutes(p *gin.RouterGroup, s *Service) {
	p.GET("/:id/documents", func(c *gin.Context) {
		list, err := s.repo.Documents(c, c.Param("id"))

		data := gin.H{"documents": list}

		httpx.Respond(c, 200, data, err, statusFor)
	})

	p.GET("/:id/documents/:docId", func(c *gin.Context) {
		d, data, err := s.repo.DocumentFile(
			c, c.Param("id"), c.Param("docId"),
		)
		if err != nil {
			httpx.Respond(c, 200, nil, err, statusFor)
			return
		}

		name := d.Kind + extensions[d.MimeType]

		c.Header("Content-Disposition",
			`attachment; filename="`+name+`"`)
		c.Data(200, d.MimeType, data)
	})
}