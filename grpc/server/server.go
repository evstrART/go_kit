package server

import (
	"context"
	"net"

	"go.opentelemetry.io/contrib/instrumentation/google.golang.org/grpc/otelgrpc"
	"google.golang.org/grpc"

	"github.com/evstrART/go_kit/logger"
)

type Config struct {
	Host string // like "0.0.0.0:9003"
	// Interceptors for unary calls
	UnaryInterceptors []grpc.UnaryServerInterceptor
	// Interceptors for stream calls
	StreamInterceptors []grpc.StreamServerInterceptor
}

type Server struct {
	cfg      Config
	listener net.Listener
	server   *grpc.Server
}

func New(ctx context.Context, cfg Config) *Server {
	if cfg.Host == "" {
		logger.Fatalf(ctx, "error with gRPC starting: empty host - bad host")
	}

	listener, err := net.Listen("tcp", cfg.Host)
	if err != nil {
		logger.Fatalf(ctx, "gRPC: failed to listen on %s, error: %v", err)
	}

	return &Server{
		cfg:      cfg,
		listener: listener,
		server: grpc.NewServer(grpc.ChainUnaryInterceptor(cfg.UnaryInterceptors...),
			grpc.ChainStreamInterceptor(cfg.StreamInterceptors...),
			grpc.StatsHandler(otelgrpc.NewServerHandler())),
	}
}

func (s *Server) Run(ctx context.Context) {
	logger.Infof(ctx, "gRPC: server started on %s", s.cfg.Host)
	if err := s.server.Serve(s.listener); err != nil {
		logger.Fatalf(ctx, "gRPC: failed to serve, error: %s", err)

		return
	}
}

func (s *Server) Stop() {
	s.server.Stop()
}

func (s *Server) Server() *grpc.Server {
	return s.server
}
