// Package config loads and validates the CLI's persistent configuration.
package config

import (
	"fmt"
	"net/url"
	"regexp"
	"sort"
)

const CurrentSchemaVersion = 1

var contextNamePattern = regexp.MustCompile(`^[a-z0-9][a-z0-9._-]*$`)

type File struct {
	Version        int            `mapstructure:"version"`
	CurrentContext string         `mapstructure:"current-context"`
	Defaults       Values         `mapstructure:"defaults"`
	Contexts       []ContextEntry `mapstructure:"contexts"`
}

type Values struct {
	Endpoint  *string `mapstructure:"endpoint"`
	User      *string `mapstructure:"user"`
	Namespace *string `mapstructure:"namespace"`
}

type ContextEntry struct {
	Name      string  `mapstructure:"name"`
	Endpoint  *string `mapstructure:"endpoint"`
	User      *string `mapstructure:"user"`
	Namespace *string `mapstructure:"namespace"`
}

func (e ContextEntry) Values() Values {
	return Values{Endpoint: e.Endpoint, User: e.User, Namespace: e.Namespace}
}

func (f File) Validate() error {
	if f.Version != CurrentSchemaVersion {
		return fmt.Errorf("unsupported config version %d", f.Version)
	}
	seen := make(map[string]struct{}, len(f.Contexts))
	for _, entry := range f.Contexts {
		if !contextNamePattern.MatchString(entry.Name) {
			return fmt.Errorf("invalid context name %q", entry.Name)
		}
		if _, ok := seen[entry.Name]; ok {
			return fmt.Errorf("duplicate context name %q", entry.Name)
		}
		seen[entry.Name] = struct{}{}
		if err := validateEndpoint(entry.Endpoint); err != nil {
			return fmt.Errorf("context %q: %w", entry.Name, err)
		}
	}
	if err := validateEndpoint(f.Defaults.Endpoint); err != nil {
		return fmt.Errorf("defaults: %w", err)
	}
	if f.CurrentContext != "" {
		if _, ok := seen[f.CurrentContext]; !ok {
			return fmt.Errorf("current context %q does not exist", f.CurrentContext)
		}
	}
	return nil
}

func validateEndpoint(value *string) error {
	if value == nil || *value == "" {
		return nil
	}
	u, err := url.Parse(*value)
	if err != nil || !u.IsAbs() || (u.Scheme != "http" && u.Scheme != "https") || u.User != nil {
		return fmt.Errorf("endpoint must be an absolute http or https URL without user info")
	}
	return nil
}

type Config struct {
	file     File
	contexts map[string]Values
	path     string
	empty    bool
}

func NewEmpty() *Config {
	return &Config{file: File{Version: CurrentSchemaVersion, Contexts: []ContextEntry{}}, contexts: map[string]Values{}}
}

func New(file File) (*Config, error) {
	if file.Contexts == nil {
		file.Contexts = []ContextEntry{}
	}
	if err := file.Validate(); err != nil {
		return nil, err
	}
	contexts := make(map[string]Values, len(file.Contexts))
	for _, entry := range file.Contexts {
		contexts[entry.Name] = entry.Values()
	}
	return &Config{file: file, contexts: contexts}, nil
}

func (c *Config) CurrentContextName() string         { return c.file.CurrentContext }
func (c *Config) Context(name string) (Values, bool) { value, ok := c.contexts[name]; return value, ok }
func (c *Config) Defaults() Values                   { return c.file.Defaults }
func (c *Config) ContextNames() []string {
	names := make([]string, 0, len(c.contexts))
	for name := range c.contexts {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}
func (c *Config) File() File    { return c.file }
func (c *Config) Path() string  { return c.path }
func (c *Config) IsEmpty() bool { return c.empty }
