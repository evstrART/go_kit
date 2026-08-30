# gRPC Server

Simplified gRPC server for KC Services

## Usage

```go
    // default usage
    server := grpc.New(ctx, grpc.Config{
    Host:              c.String(ServerHostFlag),
    })

    // request id middleware
    server := grpc.New(ctx, grpc.Config{
        Host:c.String(ServerHostFlag),
		UnaryInterceptors: []googleGrpc.UnaryServerInterceptor{
			grpc.DefaultRequestIDInterceptor(),
		},
    })
```

## Resolver example
```go
    type Resolver struct {
        server   *grpc.Server
        service  *grpcService.Service
    }
	
    func New(s *grpc.Server, service *grpcService.Service) *Resolver {
        r := &Resolver{
            server:   s,
            service:       service,
	    }
    
        r.initRoutes()
    
        return r
    }
    
    func (r *Resolver) initRoutes() {
        pb.RegisterServer(r.server.Server(), r.service)
    }
```