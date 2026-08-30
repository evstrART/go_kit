package alko_test

import (
	"context"
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/go-resty/resty/v2"

	"github.com/evstrART/go_kit/rest"
	"github.com/evstrART/go_kit/rest/alko"
	"github.com/evstrART/go_kit/rest/alko/mw"
)

const (
	host        = ":5555"
	metricsPort = 5554
)

func TestServer_Basic(t *testing.T) {
	ctx := context.Background()

	s := initServer(ctx, t, alko.Config{
		RestConfig: rest.Config{
			Host:        host,
			MetricsPort: metricsPort,
			IsDebug:     true,
			IsProfiling: false,
		},
		GinConfig:    alko.DefaultGinConfig,
		HTTPConfig:   alko.DefaultHTTPConfig,
		LoggerConfig: mw.LoggerDebugConfig,
	}, "/")

	if err := s.Shutdown(ctx); err != nil {
		t.Fatalf("shutdown server: %v", err)
	}
}

func TestServer_Profile(t *testing.T) {
	ctx := context.Background()

	s := initServer(ctx, t, alko.Config{
		RestConfig: rest.Config{
			Host:        host,
			MetricsPort: metricsPort,
			IsDebug:     true,
			IsProfiling: true,
		},
		GinConfig:    alko.DefaultGinConfig,
		HTTPConfig:   alko.DefaultHTTPConfig,
		LoggerConfig: mw.LoggerDebugConfig,
	}, "/")

	defer func() {
		if err := s.Shutdown(ctx); err != nil {
			t.Fatalf("shutdown server: %v", err)
		}
	}()

	cl := resty.New()

	resp, err := cl.R().Get(fmt.Sprintf("http://%s/debug/pprof/", host))
	if err != nil {
		t.Fatalf("GET /debug/pprof/: %v", err)
	}

	if resp.String() == "" {
		t.Fatal("GET /debug/pprof/: empty response")
	}

	if resp.StatusCode() != http.StatusOK {
		t.Fatalf("GET /debug/pprof/: bad status: %s", resp.Status())
	}
}

func TestMonitoringHandlers(t *testing.T) {
	ctx := context.Background()

	pathPrefix := "test"

	s := initServer(ctx, t, alko.Config{
		RestConfig: rest.Config{
			Host:        host,
			MetricsPort: metricsPort,
			IsDebug:     true,
			IsProfiling: false,
		},
		GinConfig:    alko.DefaultGinConfig,
		HTTPConfig:   alko.DefaultHTTPConfig,
		LoggerConfig: mw.LoggerDebugConfig,
	}, pathPrefix)

	defer func() {
		if err := s.Shutdown(ctx); err != nil {
			t.Fatalf("shutdown server: %v", err)
		}
	}()

	for _, test := range []struct {
		Name           string
		URL            string
		Method         string
		ExpectedStatus int
		Response       string

		WantErr bool
		Err     string
	}{
		{
			Name:           "Test ping",
			URL:            fmt.Sprintf("http://%s/%s/ping", host, pathPrefix),
			Method:         "GET",
			ExpectedStatus: 200,
			Response:       "Pong",
		},
		{
			Name:           "Test liveliness",
			URL:            fmt.Sprintf("http://%s/%s/liveliness", host, pathPrefix),
			Method:         "GET",
			ExpectedStatus: 200,
			Response:       "{\"status\":\"ok\"}",
		},
		{
			Name:           "Test readiness",
			URL:            fmt.Sprintf("http://%s/%s/readiness", host, pathPrefix),
			Method:         "GET",
			ExpectedStatus: 200,
			Response:       "{\"status\":\"ok\"}",
		},
	} {
		t.Run(test.Name, func(t *testing.T) {
			cl := resty.New()

			resp, err := cl.R().Get(test.URL)
			if err != nil {
				if !test.WantErr {
					t.Errorf("unexpected error: %s", err.Error())
				} else if test.Err != err.Error() {
					t.Errorf("unexpected error. Expected %v, got %v", test.Err, err)
				}

				return
			}

			if test.WantErr {
				t.Errorf("expected error %s but nothing got", test.Err)
			}

			if resp.StatusCode() != test.ExpectedStatus {
				t.Errorf("expected another status from response. Expected %d, got %d",
					test.ExpectedStatus, resp.StatusCode())
			}

			if resp.String() != test.Response {
				t.Errorf("unexpected response. Expected %s, got %s", test.Response, resp.String())
			}
		})
	}
}

func initServer(ctx context.Context, t *testing.T, cfg alko.Config, monitorPref string) rest.Server {
	sleep := func() {
		time.Sleep(100 * time.Millisecond)
	}

	server := alko.New(cfg)

	if server.Router() == nil {
		t.Error("server router is empty")
	}

	server.InitMonitoringRoutes(monitorPref)

	go server.Run(ctx)
	sleep()

	return server
}
