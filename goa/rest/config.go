package rest

import (
	"time"

	"github.com/evstrART/go_kit/rest"
)

type Config struct {
	RestConfig   rest.Config
	ReadTimeout  time.Duration
	WriteTimeout time.Duration
	IdleTimeout  time.Duration
}

const (
	DefaultReadTimeout = 60 * time.Second
	DefaultWriteTimeout
	DefaultIdleTimeout
)
