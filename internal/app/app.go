// Package app owns process-level CLI execution.
package app

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/ShangjinTang/golang-cli-template/internal/cmd/root"
	"github.com/ShangjinTang/golang-cli-template/internal/cmdutil"
	"github.com/ShangjinTang/golang-cli-template/internal/interaction"
	"github.com/ShangjinTang/golang-cli-template/internal/iostreams"
	"github.com/ShangjinTang/golang-cli-template/internal/version"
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
	streams := iostreams.System()
	if opts.IOStreams != nil {
		streams = opts.IOStreams
	}
	globalOptions := &cmdutil.GlobalOptions{}
	factory := &cmdutil.Factory{
		IOStreams:     streams,
		Interaction:   &interaction.Interaction{IO: streams},
		GlobalOptions: globalOptions,
		LookupEnv:     opts.LookupEnv,
		Version:       version.Current(),
	}
	cmd := root.NewCmdRoot(factory)
	cmd.SetArgs(opts.Args)
	if err := cmd.ExecuteContext(ctx); err != nil {
		fmt.Fprintf(streams.ErrOut, "error: %s\n", err)
		return exitCode(err, signalContext && ctx.Err() != nil)
	}
	return 0
}
