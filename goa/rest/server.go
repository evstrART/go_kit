package rest

import (
	"context"
	"errors"
	"fmt"
	"html"
	"net/http"
	"reflect"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/cors"

	goahttp "goa.design/goa/v3/http"

	"github.com/evstrART/go_kit/logger"
	"github.com/evstrART/go_kit/rest"
)

type server struct {
	server        *http.Server
	metricsServer *MetricsServer
	config        rest.Config
	router        rest.Router
}

func NewServer(cfg Config) rest.Server {
	mux := goahttp.NewMuxer()

	if cfg.RestConfig.IsDebug {
		// specify origin to avoid CORS error, e.g., http://localhost
		mux.Use(cors.Handler(cors.Options{
			AllowedOrigins: []string{"*"},
			AllowedHeaders: []string{
				"Origin", "Content-Type", "Accept",
				"Content-Length", "Accept-Language", "Accept-Encoding",
				"Connection", "Access-Control-Allow-Origin", "Authorization",
			},
			AllowedMethods:   []string{"GET", "POST", "HEAD", "PUT", "DELETE", "PATCH", "OPTIONS"},
			AllowCredentials: false,
		}))
	}

	mux.Use(RecoveryMiddleware)
	mux.Use(RequestIDMiddleware)
	mux.Use(LoggingMiddleware)
	mux.Use(RealIPMiddleware)

	return &server{
		metricsServer: NewMetricsServer(cfg.RestConfig.MetricsPort),
		server: &http.Server{
			Addr:         cfg.RestConfig.Host,
			ReadTimeout:  cfg.ReadTimeout,
			WriteTimeout: cfg.WriteTimeout,
			IdleTimeout:  cfg.IdleTimeout,
			Handler:      mux,
		},
		config: cfg.RestConfig,
		router: newRouter(mux),
	}
}

func (s *server) Run(ctx context.Context) {
	// We should mount notFoundHandler when goa end it's work, because goa mounts
	// it's notFoundHandler in each our handler mounting, so if we place notFoundHandler
	// in the server initialization stage our notFoundHandler will be rewritten
	s.initNotFoundHandler(ctx)

	if s.config.IsProfiling {
		s.router.GoaMuxer().Use(profilingMiddleware)
	}

	if !s.config.WithOTel {
		go s.metricsServer.Run(ctx)
	} else {
		rest.InitOtelMetrics()
	}

	logger.Infof(ctx, "REST server was started on %s", s.config.Host)
	if err := s.server.ListenAndServe(); err != nil {
		if errors.Is(err, http.ErrServerClosed) {
			logger.Info(ctx, "server stopped")

			return
		}

		logger.Fatal(ctx, "error with listening and serving: "+err.Error())
	}
}

func (s *server) Shutdown(ctx context.Context) error {
	if err := s.metricsServer.Shutdown(ctx); err != nil {
		logger.Fatal(ctx, "error with shutdowning metrics server: "+err.Error())
	}

	return s.server.Shutdown(ctx)
}

func (s *server) Router() rest.Router {
	return s.router
}

func (s *server) Config() rest.Config {
	return s.config
}

func (s *server) initNotFoundHandler(ctx context.Context) {
	chiRouter := extractChiRouter(ctx, s.router.GoaMuxer())

	chiRouter.NotFound(http.HandlerFunc(notFoundHandler))
}

func extractChiRouter(ctx context.Context, mux goahttp.Muxer) chi.Router {
	var chiRouter chi.Router
	var ok bool
	val := reflect.ValueOf(mux)

	if val.Kind() == reflect.Pointer {
		// deref goahttp.mux
		val = val.Elem()
	}

	if val.Kind() != reflect.Struct {
		logger.Fatal(ctx, "unknown muxer kind", "reflect-kind", val.Kind())
	}

	// receives chi.Router from goahttp.mux
	routerVal := val.FieldByName("Router")
	if !routerVal.IsValid() {
		logger.Fatal(ctx, `field "Router" for chi.Router is not found`, "reflect-kind", val.Kind())
	}

	if !routerVal.CanInterface() {
		logger.Fatal(ctx, `can not export field`, "reflect-kind", val.Kind())
	}

	chiRouter, ok = routerVal.Interface().(chi.Router)
	if !ok {
		logger.Fatal(
			context.Background(), "expected chi router but received another",
			"muxer-type", fmt.Sprintf("%#T", mux),
		)
	}

	return chiRouter
}

func notFoundHandler(w http.ResponseWriter, req *http.Request) {
	w.WriteHeader(http.StatusNotFound)
	//nolint // possible error
	w.Write([]byte("Cannot " + req.Method + " " + html.EscapeString(req.URL.Path)))
}
