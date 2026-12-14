package manage

import "github.com/gin-gonic/gin"

func Routes(r *gin.RouterGroup, s *Service, g Guards) {
    suspendRoutes(r, s, g)
    profileRoutes(r, s, g)
    timeOffRoutes(r, s, g)
    walkInRoutes(r, s, g)
    accountRoutes(r, s, g)
    noticeRoutes(r, s, g)
}