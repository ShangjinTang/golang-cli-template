package cmdutil

import (
	"fmt"

	"github.com/ShangjinTang/golang-cli-template/internal/config"
)

type OptionalString struct {
	Value string
	Set   bool
}
type StringCandidates struct {
	Flag          OptionalString
	Environment   OptionalString
	Context       OptionalString
	ConfigDefault OptionalString
	Builtin       string
}
type ValueSource string

const (
	SourceFlag          ValueSource = "flag"
	SourceEnvironment   ValueSource = "environment"
	SourceContext       ValueSource = "context"
	SourceConfigDefault ValueSource = "config-default"
	SourceBuiltin       ValueSource = "builtin-default"
)

type ResolvedString struct {
	Value  string
	Source ValueSource
}

func ResolveString(c StringCandidates) ResolvedString {
	if c.Flag.Set {
		return ResolvedString{c.Flag.Value, SourceFlag}
	}
	if c.Environment.Set {
		return ResolvedString{c.Environment.Value, SourceEnvironment}
	}
	if c.Context.Set {
		return ResolvedString{c.Context.Value, SourceContext}
	}
	if c.ConfigDefault.Set {
		return ResolvedString{c.ConfigDefault.Value, SourceConfigDefault}
	}
	return ResolvedString{c.Builtin, SourceBuiltin}
}

type ContextSource string

const (
	ContextSourceNone        ContextSource = "none"
	ContextSourceFlag        ContextSource = "flag"
	ContextSourceEnvironment ContextSource = "environment"
	ContextSourceFile        ContextSource = "file"
)

type SelectedContext struct {
	Name   string
	Values config.Values
	Source ContextSource
	Set    bool
}

func SelectContext(cfg *config.Config, flag OptionalString, env OptionalString) (SelectedContext, error) {
	name, source := cfg.CurrentContextName(), ContextSourceFile
	if !nameIsSet(name) {
		source = ContextSourceNone
	}
	if env.Set {
		name, source = env.Value, ContextSourceEnvironment
	}
	if flag.Set {
		name, source = flag.Value, ContextSourceFlag
	}
	if name == "" {
		if source == ContextSourceFlag || source == ContextSourceEnvironment {
			return SelectedContext{}, fmt.Errorf("context cannot be empty")
		}
		return SelectedContext{Source: ContextSourceNone}, nil
	}
	values, ok := cfg.Context(name)
	if !ok {
		return SelectedContext{}, fmt.Errorf("context %q does not exist", name)
	}
	return SelectedContext{Name: name, Values: values, Source: source, Set: true}, nil
}
func nameIsSet(value string) bool { return value != "" }
