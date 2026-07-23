// Package app owns process-level CLI execution.
package app

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"

	"github.com/ShangjinTang/golang-cli-template/internal/cmd/root"
	"github.com/ShangjinTang/golang-cli-template/internal/cmdutil"
	"github.com/ShangjinTang/golang-cli-template/internal/config"
	"github.com/ShangjinTang/golang-cli-template/internal/interaction"
	"github.com/ShangjinTang/golang-cli-template/internal/iostreams"
	"github.com/ShangjinTang/golang-cli-template/internal/observability"
	"github.com/ShangjinTang/golang-cli-template/internal/version"
	"github.com/spf13/cobra"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"
)

// Main runs the application with process defaults and returns its exit code.
func Main() int {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	return run(ctx, RunOptions{Args: os.Args[1:], IOStreams: iostreams.System(), LookupEnv: os.LookupEnv}, true)
}

// Run executes the application with injectable process dependencies.
func Run(ctx context.Context, opts RunOptions) int {
	return run(ctx, opts, false)
}

// RunOptions contains the process dependencies required for an execution.
type RunOptions struct {
	Args      []string
	IOStreams *iostreams.IOStreams
	LookupEnv func(string) (string, bool)
}

func run(ctx context.Context, opts RunOptions, signalContext bool) int {
	if opts.IOStreams == nil {
		return 1
	}
	if opts.LookupEnv == nil {
		opts.LookupEnv = os.LookupEnv
	}
	streams := opts.IOStreams
	runtime, err := observability.Setup(ctx, observability.Options{
		ServiceName:    version.Name,
		ServiceVersion: version.Version,
		ErrOut:         streams.ErrOut,
		LookupEnv:      opts.LookupEnv,
	})
	if err != nil {
		_, _ = fmt.Fprintf(streams.ErrOut, "error: %s\n", err)
		return 1
	}
	globalOptions := &cmdutil.GlobalOptions{}
	loadConfig := sync.OnceValues(func() (*config.Config, error) {
		result, err := config.Load(config.LoadOptions{
			ExplicitPath: globalOptions.Config,
			FlagSet:      globalOptions.ConfigFlagSet,
			LookupEnv:    opts.LookupEnv,
		})
		if err != nil {
			return nil, err
		}
		return result.Config, nil
	})
	factory := &cmdutil.Factory{
		IOStreams:      streams,
		Interaction:    &interaction.Interaction{IO: streams},
		GlobalOptions:  globalOptions,
		LookupEnv:      opts.LookupEnv,
		Logger:         runtime.Logger,
		SetLogLevel:    runtime.SetLevel,
		TracerProvider: runtime.TracerProvider,
		Tracer:         runtime.Tracer,
		Propagator:     runtime.Propagator,
		Config:         loadConfig,
		Version:        version.Current(),
	}
	cmd := root.NewCmdRoot(factory)
	cmd.SetArgs(opts.Args)
	ctx, span := runtime.Tracer.Start(ctx, "cli.execute")
	executed, err := cmd.ExecuteContextC(ctx)
	code := exitCode(err, signalContext && ctx.Err() != nil)
	recordExecutionSpan(span, executed, err, code)
	span.End()
	if err != nil {
		_, _ = fmt.Fprintf(streams.ErrOut, "error: %s\n", err)
	}
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if shutdownErr := runtime.Shutdown(shutdownCtx); shutdownErr != nil {
		runtime.Logger.WarnContext(ctx, "trace shutdown failed", "error", shutdownErr)
	}
	return code
}

func recordExecutionSpan(span trace.Span, executed *cobra.Command, err error, code int) {
	if executed != nil {
		span.SetAttributes(attribute.String("cli.command", executed.CommandPath()))
	}
	span.SetAttributes(
		attribute.Int("cli.exit_code", code),
		attribute.Bool("cli.interrupted", code == 130),
	)
	if code != 130 && err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
	}
}
