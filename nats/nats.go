package nats

import (
	"context"
	"errors"
	"maps"
	"strings"
	"time"

	"github.com/nats-io/nats.go"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"

	"github.com/evstrART/go_kit/logger"
)

type (
	Config struct {
		NatsURLs          []string
		DisableDisconnect bool
	}

	Client struct {
		*nats.Conn
	}
)

func NewClient(cfg Config) (*Client, error) {
	opts := []nats.Option{
		nats.Timeout(10 * time.Second),

		nats.PingInterval(5 * time.Second),
		nats.MaxPingsOutstanding(3),

		nats.ReconnectHandler(func(nc *nats.Conn) {
			logger.Info(context.Background(), "NATS reconnected to: "+nc.ConnectedUrl())
		}),

		nats.ErrorHandler(func(_ *nats.Conn, _ *nats.Subscription, err error) {
			logger.Error(context.Background(), logger.P3, "NATS async error: "+err.Error())
		}),

		nats.MaxReconnects(-1), // disable reconnect
	}

	if !cfg.DisableDisconnect {
		opts = append(opts, nats.DisconnectErrHandler(func(_ *nats.Conn, err error) {
			ctx := context.Background()
			if err != nil {
				logger.Fatal(ctx, "NATS connection closed: "+err.Error())
			}

			logger.Info(ctx, "NATS connection closed")
		}))
	}

	natsConn, err := nats.Connect(strings.Join(cfg.NatsURLs, ","), opts...)
	if err != nil {
		return nil, errors.New("error with connection to NATS: " + err.Error())
	}

	logger.Infof(context.Background(), "NATS client successfully connect to %v", cfg.NatsURLs)

	return &Client{
		Conn: natsConn,
	}, nil
}

func (c *Client) Publish(ctx context.Context, subj string, data []byte) error {
	msg := nats.NewMsg(subj)
	msg.Data = data

	return c.PublishMsg(ctx, msg)
}

func (c *Client) PublishMsg(ctx context.Context, msg *nats.Msg) error {
	ctx, span := otel.Tracer("").Start(ctx, "nats.Publish",
		trace.WithAttributes(
			attribute.String("nats.subj", msg.Subject),
		),
	)
	defer span.End()

	if msg.Header != nil {
		maps.Insert(msg.Header, maps.All(InjectHeaders(ctx)))
	} else {
		msg.Header = InjectHeaders(ctx)
	}

	return c.Conn.PublishMsg(msg)
}
