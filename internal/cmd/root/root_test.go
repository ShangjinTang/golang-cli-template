package root

import (
	"bytes"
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
		Version:       version.Info{Version: "test", Commit: "test", Date: "test"},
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
	if got := stdout.String(); got != "golang-cli-template test\ncommit: test\nbuilt: test\n" {
		t.Errorf("version output = %q", got)
	}
}
