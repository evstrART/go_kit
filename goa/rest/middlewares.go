package rest

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"runtime/debug"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/google/uuid"
	"github.com/prometheus/client_golang/prometheus"

	"github.com/evstrART/go_kit/logger"
	"github.com/evstrART/go_kit/rest"
	"github.com/evstrART/go_kit/web"
)

type realIP string

const (
	RealIPKey = realIP("real-ip")
)

func RecoveryMiddleware(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		bufWriter := NewBufferedWriter(w)
		defer func() {
			if rec := recover(); rec != nil {
				logger.Error(
					context.Background(), logger.P0, "panic was recovered",
					"recover-value", rec,
					"stack", string(debug.Stack()),
				)
				bufWriter.WriteHeader(http.StatusInternalServerError)
				bufWriter.Write( //nolint // err is always nil
					fmt.Appendf(nil, `{"status":%q, "msg_code":%q}`, web.ERROR, web.InternalErrorCode),
				)
			}

			bufWriter.Flush() //nolint // err is always nil
		}()

		h.ServeHTTP(bufWriter, r)
	})
}

func RequestIDMiddleware(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()

		header := r.Header.Get("X-Request-Id")
		if header == "" {
			header = uuid.NewString()
		}
		ctx = context.WithValue(ctx, logger.RequestIDKey, header)

		header = r.Header.Get("X-Trace-Id")
		if header != "" {
			ctx = context.WithValue(ctx, logger.TraceIDKey, header)
		}

		header = r.Header.Get("X-Package-Id")
		if header != "" {
			ctx = context.WithValue(ctx, logger.PackageIDKey, header)
		}

		r = r.WithContext(ctx)
		h.ServeHTTP(w, r)
	})
}

func LoggingMiddleware(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		h.ServeHTTP(w, r)

		// Set latency stop time
		requestDuration := time.Since(start)

		chiContext := chi.RouteContext(r.Context())
		latency := requestDuration.String()
		userAgent := r.Header.Get("User-Agent")
		ip := r.RemoteAddr
		method := r.Method
		host := r.Host
		path := r.URL.Path
		queries := r.URL.Query()
		route := chiContext.RoutePattern()
		status := 0
		if bufferedWriter, ok := w.(*bufferedWriter); ok {
			status = bufferedWriter.status
		} else {
			logger.Error(r.Context(), logger.P0, "expect bufferedWriter but other http.ResponseWriter received")
		}

		var baseAttributes []any
		baseAttributes = append(baseAttributes, "status", status)
		baseAttributes = AddAttributePair(baseAttributes, "user-agent", userAgent)
		requestAttributes := defaultRequestAttributes(
			start, method, host, path, queries, route, ip,
		)
		responseAttributes := defaultResponseAttributes(requestDuration, latency, status)

		var attributes []any
		attributes = append(attributes, baseAttributes...)
		attributes = AddAttributePair(attributes, "request", requestAttributes)
		attributes = AddAttributePair(attributes, "response", responseAttributes)

		msg := method + " request handled"
		switch {
		case status >= 200 && status < 400:
			logger.Info(r.Context(), msg, attributes...)
		case status >= 400 && status < 500:
			logger.Warn(r.Context(), msg, attributes...)
		case status >= 500:
			logger.Error(r.Context(), logger.P1, msg, attributes...)
		}

		rest.HTTPRequestsTotalCounter.With(prometheus.Labels{
			"path":        route,
			"status_code": strconv.Itoa(status),
			"method":      method,
		}).Add(1)

		rest.HTTPRequestDurationSecondsHist.With(prometheus.Labels{
			"path":        route,
			"status_code": strconv.Itoa(status),
			"method":      method,
		}).Observe(requestDuration.Seconds())

		rest.HTTPRequestWithIPCounter.With(prometheus.Labels{
			"status_code": strconv.Itoa(status),
			"ip":          ip,
		}).Add(1)
	})
}

func RealIPMiddleware(h http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()

		ip := ""

		if header := r.Header.Get("X-Forwarded-For"); header != "" {
			parts := strings.Split(header, ",")
			ip = strings.TrimSpace(parts[0])
		}

		if ip == "" {
			if header := r.Header.Get("X-Real-IP"); header != "" {
				ip = header
			}
		}

		if ip == "" {
			host, _, err := net.SplitHostPort(r.RemoteAddr)
			if err == nil {
				ip = host
			} else {
				ip = r.RemoteAddr
			}
		}

		ctx = context.WithValue(ctx, RealIPKey, ip)

		r = r.WithContext(ctx)
		h.ServeHTTP(w, r)
	})
}

func defaultRequestAttributes(start, method, host, path, query, route, ip any) map[string]any {
	attrs := make(map[string]any)

	attrs["time"] = start
	attrs["method"] = method
	attrs["host"] = host
	attrs["path"] = path
	attrs["query"] = query
	attrs["route"] = route
	attrs["ip"] = ip

	return attrs
}

func defaultResponseAttributes(end, latency, status any) map[string]any {
	attrs := make(map[string]any)

	attrs["time"] = end
	attrs["latency"] = latency
	attrs["status"] = status

	return attrs
}

func AddAttributePair(s []any, key string, value any) []any {
	s = append(s, key, value)

	return s
}
