package alko

import (
	"time"

	"github.com/evstrART/go_kit/rest"
	"github.com/evstrART/go_kit/rest/alko/mw"
)

// Config are configs that needed by Gin server.
type Config struct {
	RestConfig   rest.Config
	GinConfig    GinConfig
	HTTPConfig   HTTPConfig
	LoggerConfig mw.LoggerConfig
}

// GinConfig defines the configuration options for the gin.Engine.
type GinConfig struct {
	RedirectTrailingSlash  bool
	RedirectFixedPath      bool
	HandleMethodNotAllowed bool
	ForwardedByClientIP    bool
	UseRawPath             bool
	UnescapePathValues     bool
	RemoveExtraSlash       bool
	RemoteIPHeaders        []string
	TrustedPlatform        string
	MaxMultipartMemory     int64
	UseH2C                 bool
	ContextWithFallback    bool
	WithContentLenDetector bool
}

// DefaultGinConfig is values, set by default by gin.New.
// Prefer to base your custom config on the default one.
var DefaultGinConfig = GinConfig{
	RedirectTrailingSlash:  true,
	RedirectFixedPath:      false,
	HandleMethodNotAllowed: false,
	ForwardedByClientIP:    true,
	RemoteIPHeaders:        []string{"X-Forwarded-For", "X-Real-IP"},
	UseRawPath:             false,
	RemoveExtraSlash:       false,
	UnescapePathValues:     true,
	MaxMultipartMemory:     32 << 20,
}

// HTTPConfig is a config for http.Server.
// If timeouts are empty, no timeouts are set.
type HTTPConfig struct {
	ReadTimeout       time.Duration
	ReadHeaderTimeout time.Duration
	WriteTimeout      time.Duration
	IdleTimeout       time.Duration
	MaxHeaderBytes    int
}

// DefaultHTTPConfig is values for http.Server.
//
// Default config is all values are zero, so no timeouts are set and MaxHeaderBytes is http default.
// Prefer to base your custom config on the default one.
var DefaultHTTPConfig = HTTPConfig{
	ReadTimeout:       0,
	ReadHeaderTimeout: 0,
	WriteTimeout:      0,
	IdleTimeout:       0,
	MaxHeaderBytes:    0,
}
