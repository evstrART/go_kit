package audit

import (
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"
)

func init() {
	SetAuditLogger("unknown")
}

const (
	AuditLabel = "user-audit"

	serviceNameLabel = "service_name"
)

type AuditLogger struct {
	*zap.Logger

	serviceName string
}

func (l *AuditLogger) prepare() *zap.Logger {
	return l.With(
		zap.Bool(AuditLabel, true),
		zap.String(serviceNameLabel, l.serviceName),
	)
}

var log *AuditLogger

func SetAuditLogger(serviceName string) {
	log = newAuditLogger(serviceName)
}

func newAuditLogger(serviceName string) *AuditLogger {
	cfg := zap.NewProductionConfig()
	cfg.DisableStacktrace = true
	cfg.DisableCaller = true
	cfg.EncoderConfig.EncodeTime = zapcore.RFC3339NanoTimeEncoder

	return &AuditLogger{zap.Must(cfg.Build()), serviceName}
}
