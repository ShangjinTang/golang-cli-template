package app

import (
	"context"
	"errors"

	"github.com/ShangjinTang/golang-cli-template/internal/cmdutil"
)

func exitCode(err error, signalContext bool) int {
	if err == nil {
		return 0
	}
	if signalContext && errors.Is(err, context.Canceled) {
		return 130
	}
	var usageErr *cmdutil.UsageError
	if errors.As(err, &usageErr) {
		return 2
	}
	return 1
}
