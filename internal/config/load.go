package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/spf13/viper"
)

type PathSource string

const (
	PathSourceFlag        PathSource = "flag"
	PathSourceEnvironment PathSource = "environment"
	PathSourceDefault     PathSource = "default"
)

type LoadResult struct {
	Config *Config
	Path   string
	Source PathSource
	Empty  bool
}
type LoadOptions struct {
	ExplicitPath  string
	FlagSet       bool
	LookupEnv     func(string) (string, bool)
	UserConfigDir func() (string, error)
}

func ResolvePath(opts LoadOptions) (string, PathSource, error) {
	if opts.FlagSet {
		if opts.ExplicitPath == "" {
			return "", "", fmt.Errorf("--config cannot be empty")
		}
		return opts.ExplicitPath, PathSourceFlag, nil
	}
	if value, ok := opts.LookupEnv("GOLANG_CLI_TEMPLATE_CONFIG"); ok {
		if value == "" {
			return "", "", fmt.Errorf("GOLANG_CLI_TEMPLATE_CONFIG cannot be empty")
		}
		return value, PathSourceEnvironment, nil
	}
	dir, err := opts.UserConfigDir()
	if err != nil {
		return "", "", fmt.Errorf("resolve user config directory: %w", err)
	}
	return filepath.Join(dir, "golang-cli-template", "config.yaml"), PathSourceDefault, nil
}

func Load(opts LoadOptions) (*LoadResult, error) {
	if opts.LookupEnv == nil {
		opts.LookupEnv = os.LookupEnv
	}
	if opts.UserConfigDir == nil {
		opts.UserConfigDir = os.UserConfigDir
	}
	path, source, err := ResolvePath(opts)
	if err != nil {
		return nil, err
	}
	v := viper.New()
	v.SetConfigFile(path)
	v.SetConfigType("yaml")
	if err := v.ReadInConfig(); err != nil {
		if errors.Is(err, os.ErrNotExist) && source == PathSourceDefault {
			cfg := NewEmpty()
			cfg.path, cfg.empty = path, true
			return &LoadResult{Config: cfg, Path: path, Source: source, Empty: true}, nil
		}
		return nil, fmt.Errorf("read configuration: %w", err)
	}
	var file File
	if err := v.UnmarshalExact(&file); err != nil {
		return nil, fmt.Errorf("decode configuration: %w", err)
	}
	cfg, err := New(file)
	if err != nil {
		return nil, fmt.Errorf("validate configuration: %w", err)
	}
	cfg.path = path
	return &LoadResult{Config: cfg, Path: path, Source: source}, nil
}
