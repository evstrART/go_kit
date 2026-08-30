package redis_test

import (
	"context"
	"testing"

	"github.com/evstrART/go_kit/redis"
	"github.com/evstrART/go_kit/tests"
)

func TestCreatingRedisClient(t *testing.T) {
	ctx := context.Background()
	cfg := tests.ContainerConfig{
		Image: "redis:latest",
		Port:  "6379",
	}
	container := tests.StartContainer(t, cfg, nil)
	defer tests.StopContainer(t, container.ID)

	client, err := redis.NewClientWithoutSentinel(
		redis.SingleInstanceConfig{
			URL: "redis://" + container.Host,
		},
	)

	if err != nil {
		t.Errorf("error with creating Redis client: %s", err.Error())
	}

	if client.Ping(ctx) != nil {
		t.Errorf("error with pinging Redis client: %s", err.Error())
	}

	err = client.Close()
	if err != nil {
		t.Errorf("error with stopping Redis client: %s", err.Error())
	}
}

func TestIncorrectURL(t *testing.T) {
	_, err := redis.NewClientWithoutSentinel(
		redis.SingleInstanceConfig{
			URL: "https://google.com",
		},
	)
	if err == nil {
		t.Error("expected error but nothing got")
	} else if err.Error() != "failed to parse URL for Redis: redis: invalid URL scheme: https" {
		t.Errorf("expected another error but got %s", err.Error())
	}
}
