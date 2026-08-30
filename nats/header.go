package nats

import (
	"context"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/propagation"
)

func InjectHeaders(ctx context.Context) map[string][]string {
	h := make(propagation.HeaderCarrier)
	otel.GetTextMapPropagator().Inject(ctx, h)

	return h
}

func ExtractHeaders(ctx context.Context, headers map[string][]string) context.Context {
	return otel.GetTextMapPropagator().Extract(ctx, propagation.HeaderCarrier(headers))
}
