package ws

import "time"

type Config struct {
	MaxReadMessages  int
	MaxWriteRequests int
	WriteWait        time.Duration
	PongWait         time.Duration
	CloseWait        time.Duration
	PingPeriod       time.Duration
	MaxMessageSize   int64
	MaxMessagePerMin int

	PingDataGenerator func() string
	PongHandler       func(appData string) error
}

var DefaultConfig = Config{
	MaxReadMessages:  2,
	MaxWriteRequests: 2,
	WriteWait:        1 * time.Second,
	PongWait:         60 * time.Second,
	CloseWait:        5 * time.Second,
	PingPeriod:       60 * time.Second,
	MaxMessageSize:   1024,
	MaxMessagePerMin: 270,
}

func (cfg *Config) setMissed() {
	if cfg.MaxMessagePerMin == 0 {
		cfg.MaxMessagePerMin = DefaultConfig.MaxMessagePerMin
	}

	if cfg.MaxMessageSize == 0 {
		cfg.MaxMessageSize = DefaultConfig.MaxMessageSize
	}

	if cfg.MaxReadMessages == 0 {
		cfg.MaxReadMessages = DefaultConfig.MaxReadMessages
	}

	if cfg.MaxWriteRequests == 0 {
		cfg.MaxWriteRequests = DefaultConfig.MaxWriteRequests
	}

	if cfg.PingPeriod == 0 {
		cfg.PingPeriod = DefaultConfig.PingPeriod
	}

	if cfg.PongWait == 0 {
		cfg.PongWait = DefaultConfig.PongWait
	}

	if cfg.WriteWait == 0 {
		cfg.WriteWait = DefaultConfig.WriteWait
	}

	if cfg.CloseWait == 0 {
		cfg.CloseWait = DefaultConfig.CloseWait
	}
}
