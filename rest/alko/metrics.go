package alko

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus/promhttp"

	"github.com/evstrART/go_kit/logger"
	"github.com/evstrART/go_kit/rest"
)

type MetricsServer struct {
	Port   int
	server *http.Server
}

func NewMetricsServer(port int) *MetricsServer {
	if port == 0 {
		port = 4000
	}

	r := gin.New()
	r.Use(gin.Recovery())

	rest.InitMetrics()
	r.GET("/metrics", gin.WrapH(promhttp.Handler()))

	srv := http.Server{
		Addr:              fmt.Sprintf("0.0.0.0:%d", port),
		ReadHeaderTimeout: 1 * time.Minute,
		Handler:           r,
	}

	return &MetricsServer{
		Port:   port,
		server: &srv,
	}
}

func (s *MetricsServer) Run(ctx context.Context) {
	logger.Infof(ctx, "Metrics server was started on :%d", s.Port)
	if err := s.server.ListenAndServe(); err != nil {
		if !errors.Is(err, http.ErrServerClosed) {
			logger.Fatal(ctx, "Metrics server was stopped", logger.ErrorLabel, err)
		}
	}
}

func (s *MetricsServer) Shutdown(ctx context.Context) error {
	return s.server.Shutdown(ctx)
}
