package rest

import (
	"context"
	"errors"
	"fmt"
	"net/http"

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

	rest.InitMetrics()
	mux := http.NewServeMux()
	mux.Handle("GET /metrics", promhttp.Handler())

	server := &http.Server{
		Addr:         fmt.Sprintf(":%d", port),
		ReadTimeout:  DefaultReadTimeout,
		IdleTimeout:  DefaultIdleTimeout,
		WriteTimeout: DefaultWriteTimeout,
		Handler:      mux,
	}

	return &MetricsServer{
		Port:   port,
		server: server,
	}
}

func (ms *MetricsServer) Run(ctx context.Context) {
	logger.Infof(ctx, "Metrics server was started on :%d", ms.Port)
	if err := ms.server.ListenAndServe(); err != nil {
		if errors.Is(err, http.ErrServerClosed) {
			logger.Info(ctx, "metrics server stopped")

			return
		}

		logger.Fatal(ctx, "Metrics server was stopped", logger.ErrorLabel, err)
	}
}

func (ms *MetricsServer) Shutdown(ctx context.Context) error {
	return ms.server.Shutdown(ctx)
}
