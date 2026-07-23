package root

import (
	"bytes"
	"log/slog"
	"strings"
	"testing"

	"github.com/ShangjinTang/golang-cli-template/internal/cmdutil"
	"github.com/ShangjinTang/golang-cli-template/internal/interaction"
	"github.com/ShangjinTang/golang-cli-template/internal/iostreams"
	"github.com/ShangjinTang/golang-cli-template/internal/version"
	"github.com/spf13/cobra"
)

func newTestRoot() (*bytes.Buffer, *cobra.Command) {
	var stdout, stderr bytes.Buffer
	factory := &cmdutil.Factory{
		IOStreams:     &iostreams.IOStreams{Out: &stdout, ErrOut: &stderr},
		Interaction:   &interaction.Interaction{},
		GlobalOptions: &cmdutil.GlobalOptions{},
		LookupEnv:     func(string) (string, bool) { return "", false },
		Logger:        slog.New(slog.NewTextHandler(&stderr, nil)),
		SetLogLevel:   func(slog.Level) {},
		Version:       version.Info{Name: version.Name, Version: "test", Commit: "test", Date: "test"},
	}
	factory.Interaction.IO = factory.IOStreams
	return &stdout, NewCmdRoot(factory)
}

func TestNewCmdRootHelp(t *testing.T) {
	stdout, cmd := newTestRoot()
	cmd.SetArgs([]string{"--help"})

	if err := cmd.Execute(); err != nil {
		t.Fatalf("Execute() error = %v", err)
	}
	if got := stdout.String(); !strings.Contains(got, "A maintainable Go CLI template") {
		t.Errorf("help output = %q, want root description", got)
	}
}

func TestNewCmdRootVersion(t *testing.T) {
	stdout, cmd := newTestRoot()
	cmd.SetArgs([]string{"version"})

	if err := cmd.Execute(); err != nil {
		t.Fatalf("Execute() error = %v", err)
	}
	if got := stdout.String(); got != version.Name+" test\ncommit: test\nbuilt: test\n" {
		t.Errorf("version output = %q", got)
	}
}

func TestLogLevelFlagOverridesEnvironment(t *testing.T) {
	streams := iostreams.Test()
	var got slog.Level
	factory := &cmdutil.Factory{
		IOStreams:     streams.IO,
		Interaction:   &interaction.Interaction{IO: streams.IO},
		GlobalOptions: &cmdutil.GlobalOptions{},
		LookupEnv: func(name string) (string, bool) {
			if name == "GOLANG_CLI_TEMPLATE_LOG_LEVEL" {
				return "error", true
			}
			return "", false
		},
		Logger:      slog.New(slog.NewTextHandler(streams.Stderr, nil)),
		SetLogLevel: func(level slog.Level) { got = level },
		Version:     version.Info{},
	}
	cmd := NewCmdRoot(factory)
	cmd.SetArgs([]string{"--log-level", "debug", "version"})
	if err := cmd.Execute(); err != nil {
		t.Fatalf("Execute() error = %v", err)
	}
	if got != slog.LevelDebug {
		t.Errorf("log level = %v, want debug", got)
	}
}
