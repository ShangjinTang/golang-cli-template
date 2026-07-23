package version

import (
	"bytes"
	"context"
	"testing"

	"github.com/ShangjinTang/golang-cli-template/internal/cmdutil"
	"github.com/ShangjinTang/golang-cli-template/internal/iostreams"
	buildversion "github.com/ShangjinTang/golang-cli-template/internal/version"
)

func TestOptionsRun(t *testing.T) {
	t.Parallel()

	var output bytes.Buffer
	opts := Options{Factory: &cmdutil.Factory{
		IOStreams: &iostreams.IOStreams{Out: &output},
		Version:   buildversion.Info{Name: buildversion.Name, Version: "v1.2.3", Commit: "abc123", Date: "2026-07-23"},
	}}

	if err := opts.Run(context.Background()); err != nil {
		t.Fatalf("Run() error = %v", err)
	}

	want := buildversion.Name + " v1.2.3\ncommit: abc123\nbuilt: 2026-07-23\n"
	if got := output.String(); got != want {
		t.Errorf("Run() output = %q, want %q", got, want)
	}
}
