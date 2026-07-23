package observability

import (
	"bytes"
	"context"
	"testing"
)

func TestSetupTelemetryDisabled(t *testing.T) {
	var output bytes.Buffer
	runtime, err := Setup(context.Background(), Options{
		ServiceName: "test", ServiceVersion: "test", ErrOut: &output,
		LookupEnv: func(string) (string, bool) { return "", false },
	})
	if err != nil {
		t.Fatalf("Setup() error = %v", err)
	}
	if runtime.TracerProvider == nil || runtime.Tracer == nil || runtime.Propagator == nil {
		t.Error("Setup() returned incomplete no-op runtime")
	}
	if err := runtime.Shutdown(context.Background()); err != nil {
		t.Errorf("Shutdown() error = %v", err)
	}
}

func TestTracingEnabled(t *testing.T) {
	tests := map[string]struct {
		env  map[string]string
		want bool
	}{
		"default disabled":       {want: false},
		"application enabled":    {env: map[string]string{"GOLANG_CLI_TEMPLATE_TELEMETRY": "true"}, want: true},
		"sdk disabled overrides": {env: map[string]string{"GOLANG_CLI_TEMPLATE_TELEMETRY": "true", "OTEL_SDK_DISABLED": "true"}, want: false},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			got, err := tracingEnabled(func(name string) (string, bool) {
				value, ok := tt.env[name]
				return value, ok
			})
			if err != nil || got != tt.want {
				t.Errorf("tracingEnabled() = (%v, %v), want (%v, nil)", got, err, tt.want)
			}
		})
	}
}
