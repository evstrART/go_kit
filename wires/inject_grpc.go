package wires

import (
	"context"

	"github.com/urfave/cli/v2"

	googleGrpc "google.golang.org/grpc"

	grpc "github.com/evstrART/go_kit/grpc/server"
)

var (
	GrpcServerHost = "grpc-server-host"
)

var GrpcServerHostFlag = &cli.StringFlag{
	Name:    GrpcServerHost,
	Usage:   "grpc server host",
	EnvVars: []string{"GRPC_SERVER_HOST"},
}

func ProvideGrpcServer(ctx context.Context, c *cli.Context) *grpc.Server {
	return grpc.New(ctx, grpc.Config{
		Host:              c.String(GrpcServerHost),
		UnaryInterceptors: []googleGrpc.UnaryServerInterceptor{grpc.DefaultRequestIDInterceptor()},
	})
}
