package nats

import (
	"context"
	"errors"

	"github.com/nats-io/nats.go"
	"github.com/nats-io/nats.go/jetstream"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"
)

type JetstreamClient struct {
	jetstream.JetStream
}

func NewJetStream(client *Client, opts ...jetstream.JetStreamOpt) (*JetstreamClient, error) {
	js, err := jetstream.New(client.Conn, opts...)
	if err != nil {
		return nil, errors.New("error with creating jetstream: " + err.Error())
	}

	return &JetstreamClient{
		JetStream: js,
	}, nil
}

func (j *JetstreamClient) Publish(
	ctx context.Context,
	subj string,
	data []byte,
	opts ...jetstream.PublishOpt,
) (*jetstream.PubAck, error) {
	ctx, span := otel.Tracer("").Start(ctx, "nats.jetstream.Publish",
		trace.WithAttributes(
			attribute.String("nats.subj", subj),
		),
	)
	defer span.End()

	msg := nats.NewMsg(subj)
	msg.Data = data

	return j.PublishMsg(ctx, msg, opts...)
}

func (j *JetstreamClient) PublishMsg(
	ctx context.Context,
	msg *nats.Msg,
	opts ...jetstream.PublishOpt,
) (*jetstream.PubAck, error) {
	ctx, span := otel.Tracer("").Start(ctx, "nats.jetstream.PublishMsg",
		trace.WithAttributes(
			attribute.String("nats.subj", msg.Subject),
		),
	)
	defer span.End()

	msg.Header = InjectHeaders(ctx)

	return j.JetStream.PublishMsg(ctx, msg, opts...)
}

func (j *JetstreamClient) PublishAsync(
	ctx context.Context,
	subj string,
	data []byte,
	opts ...jetstream.PublishOpt,
) (jetstream.PubAckFuture, error) {
	msg := nats.NewMsg(subj)
	msg.Data = data

	return j.PublishMsgAsync(ctx, msg, opts...)
}

func (j *JetstreamClient) PublishMsgAsync(
	ctx context.Context,
	msg *nats.Msg,
	opts ...jetstream.PublishOpt,
) (jetstream.PubAckFuture, error) {
	ctx, span := otel.Tracer("").Start(ctx, "nats.jetstream.PublishMsgAsync",
		trace.WithAttributes(
			attribute.String("nats.subj", msg.Subject),
		),
	)
	defer span.End()

	msg.Header = InjectHeaders(ctx)

	return j.JetStream.PublishMsgAsync(msg, opts...)
}
