package dsl

import (
	"context"
	"fmt"
	"net/http"

	"github.com/evstrART/go_kit/logger"
)

// ErrHandler is called whenever a response fails to be encoded
func ErrHandler(ctx context.Context, _ http.ResponseWriter, err error) {
	err = fmt.Errorf("error with encoding response: %s", err.Error())
	logger.Error(ctx, logger.P0, err.Error())
}
