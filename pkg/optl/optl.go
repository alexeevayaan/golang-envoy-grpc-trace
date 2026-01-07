package optl

import (
	"context"
	"fmt"

	"github.com/alexeevayaan/golang-envoy-grpc-trace/pkg/optl/tracer"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracegrpc"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/sdk/resource"
	"go.opentelemetry.io/otel/sdk/trace"
	semconv "go.opentelemetry.io/otel/semconv/v1.38.0"
)

type Config struct {
	AppName   string  `envconfig:"APP_NAME"`
	Endpoint  string  `envconfig:"OTEL_ENDPOINT"`
	Namespace string  `envconfig:"OTEL_NAMESPACE"`
	Ratio     float64 `default:"1.0"                envconfig:"OTEL_RATIO"`
}

var shutdownTracing func(ctx context.Context) error

func Init(ctx context.Context, appName string, endpoint string) error {

	res := resource.NewWithAttributes(
		semconv.SchemaURL,
		semconv.ServiceName(appName),
	)

	exporter, err := otlptracegrpc.New(ctx,
		otlptracegrpc.WithEndpoint(endpoint),
		otlptracegrpc.WithInsecure(),
	)
	if err != nil {
		return fmt.Errorf("otlptracegrpc.New: %w", err)
	}

	provider := trace.NewTracerProvider(
		trace.WithBatcher(exporter),
		trace.WithResource(res),
	)

	shutdownTracing = provider.Shutdown

	otel.SetTracerProvider(provider)

	otel.SetTextMapPropagator(propagation.NewCompositeTextMapPropagator(
		propagation.TraceContext{},
		propagation.Baggage{}),
	)

	tracer.Init(otel.Tracer(appName))

	return nil
}

func Close() {
	if shutdownTracing == nil {
		return
	}

	err := shutdownTracing(context.Background())
	if err != nil {
		fmt.Println("otel: failed to shutdown tracing")
	}

	fmt.Println("otel: closed")
}
