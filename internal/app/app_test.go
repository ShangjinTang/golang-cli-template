package app

import (
	"bytes"
	"context"
	"errors"
	"testing"

	"github.com/ShangjinTang/golang-cli-template/internal/cmdutil"
	"github.com/ShangjinTang/golang-cli-template/internal/iostreams"
	"github.com/spf13/cobra"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
)

func TestExitCode(t *testing.T) {
	tests := map[string]struct {
		err      error
		signaled bool
		want     int
	}{
		"success":               {want: 0},
		"usage":                 {err: cmdutil.NewUsageError(errors.New("bad flag")), want: 2},
		"general":               {err: errors.New("failed"), want: 1},
		"signal cancellation":   {err: context.Canceled, signaled: true, want: 130},
		"internal cancellation": {err: context.Canceled, want: 1},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			if got := exitCode(tt.err, tt.signaled); got != tt.want {
				t.Errorf("exitCode() = %d, want %d", got, tt.want)
			}
		})
	}
}

func TestRecordExecutionSpanAttributes(t *testing.T) {
	recorder := tracetest.NewSpanRecorder()
	provider := sdktrace.NewTracerProvider(sdktrace.WithSpanProcessor(recorder))
	defer func() { _ = provider.Shutdown(context.Background()) }()
	_, span := provider.Tracer("test").Start(context.Background(), "cli.execute")
	cmd := &cobra.Command{Use: "show"}
	cmd.SetArgs(nil)
	root := &cobra.Command{Use: "template"}
	root.AddCommand(cmd)

	recordExecutionSpan(span, cmd, errors.New("failed"), 1)
	span.End()

	spans := recorder.Ended()
	if len(spans) != 1 {
		t.Fatalf("ended spans = %d, want 1", len(spans))
	}
	attributes := spans[0].Attributes()
	want := map[string]any{"cli.command": "template show", "cli.exit_code": int64(1), "cli.interrupted": false}
	for key, value := range want {
		for _, attribute := range attributes {
			if string(attribute.Key) == key && attribute.Value.AsInterface() == value {
				goto found
			}
		}
		t.Errorf("attribute %s = not found with value %v; got %v", key, value, attributes)
	found:
	}
}

func TestRunWritesErrorOnceToStderr(t *testing.T) {
	streams := iostreams.Test()
	code := Run(context.Background(), RunOptions{
		Args:      []string{"--unknown"},
		IOStreams: streams.IO,
		LookupEnv: func(string) (string, bool) { return "", false },
	})

	if code != 2 {
		t.Errorf("Run() code = %d, want 2", code)
	}
	if got := streams.Stderr.String(); got == "" || bytes.Count([]byte(got), []byte("error:")) != 1 {
		t.Errorf("stderr = %q, want exactly one error", got)
	}
	if got := streams.Stdout.String(); got != "" {
		t.Errorf("stdout = %q, want empty", got)
	}
}
