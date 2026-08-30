package server

import (
	"context"

	"github.com/google/uuid"
	"google.golang.org/grpc"
	"google.golang.org/grpc/metadata"

	"github.com/evstrART/go_kit/logger"
)

const RequestIDKey = "request-id"

// DefaultRequestIDInterceptor provides middleware to parse request-id from a client.
// If request-id is empty or 'not-provided', it will be set as new UUIDv4
func DefaultRequestIDInterceptor() grpc.UnaryServerInterceptor {
	return requestIDInterceptor
}

func requestIDInterceptor(
	ctx context.Context,
	req any,
	_ *grpc.UnaryServerInfo,
	handler grpc.UnaryHandler,
) (resp any, err error) {
	md, ok := metadata.FromIncomingContext(ctx)
	if !ok {
		md = metadata.New(nil)
	}

	var reqID string

	ids := md.Get(RequestIDKey)
	if ids != nil {
		if len(ids) > 0 {
			reqID = ids[0]
		}

		if reqID == "not-provided" || reqID == "" {
			md.Delete(RequestIDKey)
			reqID = uuid.NewString()
			md.Append(RequestIDKey, reqID)
			ctx = metadata.NewIncomingContext(ctx, md)
		}
	} else {
		reqID = uuid.New().String()
		md.Append(RequestIDKey, reqID)
		ctx = metadata.NewIncomingContext(ctx, md)
	}

	ctx = context.WithValue(ctx, logger.RequestIDKey, reqID)

	return handler(ctx, req)
}
