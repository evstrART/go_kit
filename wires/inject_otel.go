package wires

import (
	"context"
	"time"

	"github.com/urfave/cli/v2"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/exporters/otlp/otlpmetric/otlpmetricgrpc"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracegrpc"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/sdk/metric"
	"go.opentelemetry.io/otel/sdk/resource"

	sdktrace "go.opentelemetry.io/otel/sdk/trace"

	"github.com/evstrART/go_kit/logger"
)

var (
	OtlpHost = "otlp-host"
)

var OtlpHostFlag = &cli.StringFlag{
	Name:    OtlpHost,
	Usage:   "OpenTelemetry host",
	EnvVars: []string{"OTLP_HOST"},
}

type TracingShutdown func(ctx context.Context) error
type MetricShutdown func(ctx context.Context) error

func ProvideTracing(serviceName string) func(c *cli.Context) (TracingShutdown, error) {
	return func(c *cli.Context) (TracingShutdown, error) {
		otlpHost := c.String(OtlpHost)
		if otlpHost == "" {
			logger.Info(c.Context, "Tracing is disabled, no OTLP host provided")

			return TracingShutdown(func(_ context.Context) error {
				return nil
			}), nil
		}

		traceExporter, err := otlptrace.New(
			c.Context,
			otlptracegrpc.NewClient(
				otlptracegrpc.WithInsecure(),
				otlptracegrpc.WithEndpoint(otlpHost),
			),
		)
		if err != nil {
			return nil, err
		}

		resources, err := resource.New(
			c.Context,
			resource.WithAttributes(
				attribute.String("service.name", serviceName),
				attribute.String("library.language", "go"),
			),
		)
		if err != nil {
			return nil, err
		}

		tp := sdktrace.NewTracerProvider(
			sdktrace.WithSampler(sdktrace.AlwaysSample()),
			sdktrace.WithBatcher(traceExporter),
			sdktrace.WithResource(resources),
		)

		otel.SetTracerProvider(tp)

		otel.SetTextMapPropagator(propagation.NewCompositeTextMapPropagator(
			propagation.TraceContext{},
			propagation.Baggage{},
		))

		otel.SetErrorHandler(otel.ErrorHandlerFunc(func(err error) {
			if err != nil {
				logger.Error(
					c.Context,
					logger.P1,
					"OpenTelemetry error: "+err.Error(),
				)
			}
		}))

		return tp.Shutdown, nil
	}
}

func ProvideMetrics(serviceName string) func(c *cli.Context) (MetricShutdown, error) {
	return func(c *cli.Context) (MetricShutdown, error) {
		otlpHost := c.String(OtlpHost)
		if otlpHost == "" {
			logger.Info(c.Context, "Metrics are disabled, no OTLP host provided")

			return MetricShutdown(func(_ context.Context) error {
				return nil
			}), nil
		}

		metricExporter, err := otlpmetricgrpc.New(
			c.Context,
			otlpmetricgrpc.WithInsecure(),
			otlpmetricgrpc.WithEndpoint(otlpHost),
		)
		if err != nil {
			return nil, err
		}

		resources, err := resource.New(
			c.Context,
			resource.WithAttributes(
				attribute.String("service.name", serviceName),
				attribute.String("library.language", "go"),
			),
		)
		if err != nil {
			return nil, err
		}

		meterProvider := metric.NewMeterProvider(
			metric.WithResource(resources),
			metric.WithReader(metric.NewPeriodicReader(
				metricExporter,
				metric.WithInterval(1*time.Minute))),
		)

		otel.SetMeterProvider(meterProvider)

		return meterProvider.Shutdown, nil
	}
}
