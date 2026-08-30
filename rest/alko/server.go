package alko

import (
	"context"
	"errors"
	"net/http"

	"github.com/gin-contrib/cors"
	"github.com/gin-contrib/pprof"
	"github.com/gin-gonic/gin"

	"github.com/evstrART/go_kit/logger"
	"github.com/evstrART/go_kit/pkg/otelgin"
	"github.com/evstrART/go_kit/rest"
	"github.com/evstrART/go_kit/rest/alko/mw"
)

type server struct {
	config        rest.Config
	server        *http.Server
	metricsServer *MetricsServer
	router        rest.Router
}

// New returns new server with Gin router. If ginCfg is a nil, default cfg is used
func New(cfg Config) rest.Server {
	if cfg.RestConfig.IsDebug {
		gin.SetMode(gin.DebugMode)
	} else {
		gin.SetMode(gin.ReleaseMode)
	}

	r := gin.New()
	r.HandleMethodNotAllowed = true

	applyConfig(r, cfg.GinConfig)

	if cfg.RestConfig.IsProfiling {
		pprof.Register(r)
	}

	if cfg.RestConfig.IsDebug {
		r.Use(cors.New(cors.Config{
			AllowOrigins:     []string{"*"},
			AllowMethods:     []string{"*"},
			AllowHeaders:     []string{"*"},
			AllowCredentials: false,
		}))
	}

	srv := http.Server{
		Addr:                         cfg.RestConfig.Host,
		Handler:                      r,
		DisableGeneralOptionsHandler: false,
		TLSConfig:                    nil,
		ReadTimeout:                  cfg.HTTPConfig.ReadTimeout,
		ReadHeaderTimeout:            cfg.HTTPConfig.ReadHeaderTimeout,
		WriteTimeout:                 cfg.HTTPConfig.WriteTimeout,
		IdleTimeout:                  cfg.HTTPConfig.IdleTimeout,
		MaxHeaderBytes:               cfg.HTTPConfig.MaxHeaderBytes,
	}

	logMW := mw.Logger
	if cfg.RestConfig.WithOTel {
		logMW = mw.OTelLogger

		var opts []otelgin.Option
		if !cfg.LoggerConfig.WithRequestBodyLength {
			opts = append(opts, otelgin.WithDisableContentLength())
		}

		r.Use(otelgin.Middleware("http-gin-server", opts...))
	}

	r.Use(gin.Recovery())
	if cfg.GinConfig.WithContentLenDetector {
		r.Use(mw.ContentLenDetector)
	}
	r.Use(mw.RequestID())
	r.Use(logMW(cfg.LoggerConfig))

	return &server{
		server:        &srv,
		metricsServer: NewMetricsServer(cfg.RestConfig.MetricsPort),
		config:        cfg.RestConfig,
		router:        newRouter(r),
	}
}

func (s *server) Run(ctx context.Context) {
	if !s.config.WithOTel {
		go s.metricsServer.Run(ctx)
	} else {
		rest.InitOtelMetrics()
	}

	logger.Infof(ctx, "REST server was started on %s", s.config.Host)
	if err := s.server.ListenAndServe(); err != nil {
		if !errors.Is(err, http.ErrServerClosed) {
			logger.Fatal(ctx, "the REST server was stopped", logger.ErrorLabel, err)
		}
	}
}

func (s *server) Shutdown(ctx context.Context) error {
	if err := s.metricsServer.Shutdown(ctx); err != nil {
		logger.Error(ctx, logger.P4, "stop metrics server", logger.ErrorLabel, err.Error())
	}

	return s.server.Shutdown(ctx)
}

func (s *server) Config() rest.Config {
	return s.config
}

func (s *server) Router() rest.Router {
	return s.router
}

func applyConfig(e *gin.Engine, cfg GinConfig) {
	e.RedirectTrailingSlash = cfg.RedirectTrailingSlash
	e.RedirectFixedPath = cfg.RedirectFixedPath
	e.HandleMethodNotAllowed = cfg.HandleMethodNotAllowed
	e.ForwardedByClientIP = cfg.ForwardedByClientIP
	e.RemoteIPHeaders = cfg.RemoteIPHeaders
	e.TrustedPlatform = cfg.TrustedPlatform
	e.MaxMultipartMemory = cfg.MaxMultipartMemory
}
