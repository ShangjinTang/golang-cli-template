package observability

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"strings"

	"github.com/ShangjinTang/golang-cli-template/internal/interaction"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracehttp"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/trace"
	"go.opentelemetry.io/otel/trace/noop"
)

// Options contains dependencies needed before configuration is loaded.
type Options struct {
	ServiceName    string
	ServiceVersion string
	ErrOut         io.Writer
	LookupEnv      func(string) (string, bool)
}

// Runtime holds explicitly injected observability dependencies.
type Runtime struct {
	Logger         *slog.Logger
	TracerProvider trace.TracerProvider
	Tracer         trace.Tracer
	Propagator     propagation.TextMapPropagator

	level    *slog.LevelVar
	shutdown func(context.Context) error
}

// Setup creates a complete runtime. Trace-exporter failures degrade to no-op
// tracing so observability cannot prevent a CLI command from running.
func Setup(ctx context.Context, opts Options) (*Runtime, error) {
	if opts.ErrOut == nil {
		return nil, fmt.Errorf("observability error output is required")
	}
	if opts.LookupEnv == nil {
		return nil, fmt.Errorf("observability environment lookup is required")
	}
	level := new(slog.LevelVar)
	level.Set(slog.LevelWarn)
	runtime := &Runtime{
		Logger: slog.New(slog.NewTextHandler(opts.ErrOut, &slog.HandlerOptions{Level: level})),
		level:  level,
		Propagator: propagation.NewCompositeTextMapPropagator(
			propagation.TraceContext{},
			propagation.Baggage{},
		),
	}
	runtime.setNoopTracer()

	enabled, err := tracingEnabled(opts.LookupEnv)
	if err != nil {
		return nil, err
	}
	if !enabled {
		return runtime, nil
	}
	if err := runtime.setOTLPTracer(ctx, opts); err != nil {
		runtime.Logger.WarnContext(ctx, "trace initialization failed; tracing disabled", "error", err)
		runtime.setNoopTracer()
	}
	return runtime, nil
}

func (r *Runtime) setNoopTracer() {
	provider := noop.NewTracerProvider()
	r.TracerProvider = provider
	r.Tracer = provider.Tracer("golang-cli-template")
	r.shutdown = func(context.Context) error { return nil }
}

func (r *Runtime) setOTLPTracer(ctx context.Context, opts Options) error {
	exporter, err := otlptracehttp.New(ctx)
	if err != nil {
		return err
	}
	serviceName := opts.ServiceName
	if name, ok := opts.LookupEnv("OTEL_SERVICE_NAME"); ok && strings.TrimSpace(name) != "" {
		serviceName = name
	}
	res := resource.NewWithAttributes("",
		attribute.String("service.name", serviceName),
		attribute.String("service.version", opts.ServiceVersion),
	)
	provider := sdktrace.NewTracerProvider(
		sdktrace.WithResource(res),
		sdktrace.WithSampler(sdktrace.ParentBased(sdktrace.AlwaysSample())),
		sdktrace.WithBatcher(exporter),
	)
	r.TracerProvider = provider
	r.Tracer = provider.Tracer("golang-cli-template")
	r.shutdown = provider.Shutdown
	return nil
}

func tracingEnabled(lookup func(string) (string, bool)) (bool, error) {
	disabled, _, err := interaction.ParseBoolEnv(lookup, "OTEL_SDK_DISABLED")
	if err != nil {
		return false, err
	}
	if disabled {
		return false, nil
	}
	enabled, _, err := interaction.ParseBoolEnv(lookup, "GOLANG_CLI_TEMPLATE_TELEMETRY")
	return enabled, err
}

// SetLevel updates the local logger level after Cobra has parsed global flags.
func (r *Runtime) SetLevel(level slog.Level) { r.level.Set(level) }

// Shutdown releases trace resources.
func (r *Runtime) Shutdown(ctx context.Context) error { return r.shutdown(ctx) }
