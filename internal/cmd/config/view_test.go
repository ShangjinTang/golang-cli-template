package config

import (
	"bytes"
	"testing"

	"github.com/ShangjinTang/golang-cli-template/internal/cmdutil"
	configmodel "github.com/ShangjinTang/golang-cli-template/internal/config"
	"github.com/ShangjinTang/golang-cli-template/internal/iostreams"
)

func stringPtr(value string) *string { return &value }

func TestViewDisplaysLoadedConfiguration(t *testing.T) {
	cfg, err := configmodel.New(configmodel.File{
		Version:        configmodel.CurrentSchemaVersion,
		CurrentContext: "prod",
		Defaults:       configmodel.Values{Endpoint: stringPtr("https://default.example"), Namespace: stringPtr("")},
		Contexts: []configmodel.ContextEntry{
			{Name: "prod", Endpoint: stringPtr("https://prod.example"), User: stringPtr("alice"), Namespace: stringPtr("platform")},
			{Name: "dev", Namespace: stringPtr("development")},
		},
	})
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}
	streams := &iostreams.IOStreams{Out: new(bytes.Buffer), ErrOut: new(bytes.Buffer)}
	factory := &cmdutil.Factory{IOStreams: streams, Config: func() (*configmodel.Config, error) { return cfg, nil }}
	cmd := NewCmdConfig(factory)
	cmd.SetArgs([]string{"view"})

	if err := cmd.Execute(); err != nil {
		t.Fatalf("Execute() error = %v", err)
	}
	want := "path: \nempty: false\nversion: 1\ncurrent-context: \"prod\"\ndefaults:\n  endpoint: \"https://default.example\"\n  user: <unset>\n  namespace: \"\"\ncontexts:\n  - name: \"dev\"\n    endpoint: <unset>\n    user: <unset>\n    namespace: \"development\"\n  - name: \"prod\"\n    endpoint: \"https://prod.example\"\n    user: \"alice\"\n    namespace: \"platform\"\n"
	if got := streams.Out.(*bytes.Buffer).String(); got != want {
		t.Errorf("view output = %q, want %q", got, want)
	}
}
