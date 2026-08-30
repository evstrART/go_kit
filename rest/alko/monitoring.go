package alko

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func (s *server) InitMonitoringRoutes(pathPrefix string) {
	s.Router().Gin().GET(pathPrefix+"/ping", s.ping)
	s.Router().Gin().GET(pathPrefix+"/liveliness", s.liveliness)
	s.Router().Gin().GET(pathPrefix+"/readiness", s.readiness)
}

func (s *server) ping(c *gin.Context) {
	c.String(http.StatusOK, "Pong")
}

func (s *server) liveliness(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status": "ok",
	})
}

func (s *server) readiness(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{
		"status": "ok",
	})
}
