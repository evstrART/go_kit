package meilisearch

import (
	"context"
	"errors"
	"time"

	"github.com/meilisearch/meilisearch-go"

	"github.com/evstrART/go_kit/logger"
)

type (
	Client struct {
		meilisearch.ServiceManager
	}

	Config struct {
		Host    string
		APIKey  string
		Timeout time.Duration
	}
)

func NewClient(cfg Config) (*Client, error) {
	client := meilisearch.New(cfg.Host,
		meilisearch.WithAPIKey(cfg.APIKey),
		meilisearch.WithCustomIdleConnTimeout(cfg.Timeout),
	)

	if !client.IsHealthy() {
		return nil, errors.New("failed to connect to " + cfg.Host)
	}

	logger.Infof(context.Background(), "Meilisearch client successfully connect to %v", cfg.Host)

	return &Client{
		ServiceManager: client,
	}, nil
}
