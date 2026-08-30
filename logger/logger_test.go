package logger_test

import (
	"context"
	"testing"

	"github.com/evstrART/go_kit/logger"
)

func TestNewProductionLogger(_ *testing.T) {
	ctx := context.Background()
	// test panic
	logger.SetProductionLogger("t")

	// tests for checking panic or nil pointer
	logger.Info(ctx, "test-info")
	logger.Warn(ctx, "test-warn")
	logger.Error(ctx, logger.P2, "test-error")
	logger.Debug(ctx, "test-debug")

	logger.Infof(ctx, "test-info-%s", "formatted")
	logger.Warnf(ctx, "test-warn-%s", "formatted")
	logger.Errorf(ctx, logger.P1, "test-error-%s", "formatted")
	logger.Debugf(ctx, "test-debug-%s", "formatted")
}

func TestNewDebugLogger(_ *testing.T) {
	ctx := context.Background()
	// test panic
	logger.SetDebugLogger("t", false)

	// tests for checking panic or nil pointer
	logger.Info(ctx, "test-info")
	logger.Warn(ctx, "test-warn")
	logger.Error(ctx, logger.P2, "test-error")
	logger.Debug(ctx, "test-debug")

	logger.Infof(ctx, "test-info-%s", "formatted")
	logger.Warnf(ctx, "test-warn-%s", "formatted")
	logger.Errorf(ctx, logger.P0, "test-error-%s", "formatted")
	logger.Debugf(ctx, "test-debug-%s", "formatted")
}

// test for checking panic or nil pointer
func TestUseEmptyLogger(_ *testing.T) {
	ctx := context.Background()

	logger.Info(ctx, "test")
}

// test for checking panic or nil pointer
func TestUseEmptyLoggerLib(_ *testing.T) {
	ctx := context.Background()

	logger.Info(ctx, "test")
}
