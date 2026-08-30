package client

import (
	"go.opentelemetry.io/contrib/instrumentation/google.golang.org/grpc/otelgrpc"
	"google.golang.org/grpc"
)

// NewClient is a wrapper that includes otel tracing to grpc connection
func NewClient(target string, opts ...grpc.DialOption) (conn *grpc.ClientConn, err error) {
	return grpc.NewClient(target, append(opts, grpc.WithStatsHandler(otelgrpc.NewClientHandler()))...)
}
