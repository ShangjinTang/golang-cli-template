package namespace

import (
	"bytes"
	"testing"

	"github.com/ShangjinTang/golang-cli-template/internal/cmdutil"
	"github.com/ShangjinTang/golang-cli-template/internal/config"
	"github.com/ShangjinTang/golang-cli-template/internal/iostreams"
)

func pointer(value string) *string { return &value }

func TestShowResolvesNamespaceAcrossAllSources(t *testing.T) {
	tests := map[string]struct {
		args        string
		env         map[string]string
		context     *string
		defaultName *string
		want        string
	}{
		"flag":               {args: "--namespace flag --show-source", context: pointer("context"), defaultName: pointer("default"), want: "namespace: flag\nsource: flag\ncontext: dev\n"},
		"environment":        {args: "--show-source", env: map[string]string{"GOLANG_CLI_TEMPLATE_NAMESPACE": "environment"}, context: pointer("context"), defaultName: pointer("default"), want: "namespace: environment\nsource: environment\ncontext: dev\n"},
		"explicit empty env": {args: "--show-source", env: map[string]string{"GOLANG_CLI_TEMPLATE_NAMESPACE": ""}, context: pointer("context"), defaultName: pointer("default"), want: "namespace: \nsource: environment\ncontext: dev\n"},
		"context":            {args: "--show-source", context: pointer("context"), defaultName: pointer("default"), want: "namespace: context\nsource: context\ncontext: dev\n"},
		"config default":     {args: "--show-source", defaultName: pointer("default"), want: "namespace: default\nsource: config-default\n"},
		"builtin default":    {args: "--show-source", want: "namespace: default\nsource: builtin-default\n"},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			file := config.File{Version: config.CurrentSchemaVersion, Defaults: config.Values{Namespace: tt.defaultName}}
			if tt.context != nil {
				file.CurrentContext = "dev"
				file.Contexts = []config.ContextEntry{{Name: "dev", Namespace: tt.context}}
			}
			cfg, err := config.New(file)
			if err != nil {
				t.Fatalf("New() error = %v", err)
			}
			out := new(bytes.Buffer)
			factory := &cmdutil.Factory{
				IOStreams:     &iostreams.IOStreams{Out: out, ErrOut: new(bytes.Buffer)},
				GlobalOptions: &cmdutil.GlobalOptions{},
				LookupEnv: func(name string) (string, bool) {
					value, ok := tt.env[name]
					return value, ok
				},
				Config: func() (*config.Config, error) { return cfg, nil },
			}
			cmd := NewCmdNamespace(factory)
			cmd.SetArgs(append([]string{"show"}, splitArgs(tt.args)...))
			if err := cmd.Execute(); err != nil {
				t.Fatalf("Execute() error = %v", err)
			}
			if got := out.String(); got != tt.want {
				t.Errorf("output = %q, want %q", got, tt.want)
			}
		})
	}
}

func splitArgs(args string) []string {
	if args == "" {
		return nil
	}
	var result []string
	for _, arg := range bytes.Fields([]byte(args)) {
		result = append(result, string(arg))
	}
	return result
}
