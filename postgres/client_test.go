package postgres_test

import (
	"context"
	"testing"

	"github.com/evstrART/go_kit/postgres"
	"github.com/evstrART/go_kit/tests"
)

func Test_NewClient(t *testing.T) {
	containerConfig := tests.ContainerConfig{
		Image: "postgres:15.3-bullseye",
		Port:  "5432",
		Env: map[string]string{
			"POSTGRES_USER":     "postgres",
			"POSTGRES_PASSWORD": "mysecretpassword",
			"POSTGRES_DB":       "postgres",
		},
	}
	postgresContainer := tests.StartContainer(t, containerConfig, nil)
	defer tests.StopContainer(t, postgresContainer.ID)

	cfg := postgres.Config{
		User:       "postgres",
		Password:   "mysecretpassword",
		Host:       postgresContainer.Host,
		DBName:     "postgres",
		Schema:     "",
		DisableTLS: true,
	}
	client, err := postgres.NewClient(cfg)
	if err != nil {
		t.Fatalf("error with creating client: %s", err.Error())
	}

	if err = client.Ping(context.Background()); err != nil {
		t.Errorf("error with pinging client: %s", err.Error())
	}

	if err = client.Close(); err != nil {
		t.Errorf("error with closing client: %s", err.Error())
	}
}

func Test_IncorrectHost(t *testing.T) {
	cfg := postgres.Config{
		User:       "postgres",
		Password:   "test",
		Host:       "https://google.com",
		DBName:     "postgres",
		Schema:     "",
		DisableTLS: true,
	}

	_, err := postgres.NewClient(cfg)
	if err == nil {
		t.Error("expected error but nothing got")
	}
}
