// Package cmdutil contains dependencies shared by command constructors.
package cmdutil

import (
	"log/slog"

	"github.com/ShangjinTang/golang-cli-template/internal/config"
	"github.com/ShangjinTang/golang-cli-template/internal/interaction"
	"github.com/ShangjinTang/golang-cli-template/internal/iostreams"
	"github.com/ShangjinTang/golang-cli-template/internal/version"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/trace"
)

// Factory holds dependencies for one root-command execution.
// It must not be reused for another Execute call.
type Factory struct {
	IOStreams      *iostreams.IOStreams
	Interaction    *interaction.Interaction
	GlobalOptions  *GlobalOptions
	LookupEnv      func(string) (string, bool)
	Logger         *slog.Logger
	SetLogLevel    func(slog.Level)
	TracerProvider trace.TracerProvider
	Tracer         trace.Tracer
	Propagator     propagation.TextMapPropagator
	Config         func() (*config.Config, error)
	Version        version.Info
}
