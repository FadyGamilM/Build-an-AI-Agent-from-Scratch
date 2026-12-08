package agent

import (
	"context"
	"os"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracegrpc"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
)

// InitTracing sends spans to Laminar over OTLP/gRPC (TLS is the default).
// It returns a shutdown func that flushes pending spans: call it before the program exits.
// Without LMNR_PROJECT_API_KEY it does nothing, so the agent still runs untraced.
func InitTracing(ctx context.Context) (func(context.Context) error, error) {
	key := os.Getenv("LMNR_PROJECT_API_KEY")
	if key == "" {
		return func(context.Context) error { return nil }, nil
	}

	exp, err := otlptracegrpc.New(ctx,
		otlptracegrpc.WithEndpoint("api.lmnr.ai:8443"),
		otlptracegrpc.WithHeaders(map[string]string{"authorization": "Bearer " + key}),
	)
	if err != nil {
		return nil, err
	}

	tp := sdktrace.NewTracerProvider(sdktrace.WithBatcher(exp))
	otel.SetTracerProvider(tp)
	return tp.Shutdown, nil
}
