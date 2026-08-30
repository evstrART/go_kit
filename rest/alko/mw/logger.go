package mw

import (
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/prometheus/client_golang/prometheus"

	"github.com/evstrART/go_kit/logger"
	"github.com/evstrART/go_kit/rest"
	"github.com/evstrART/go_kit/rest/attributeutils"
	"github.com/evstrART/go_kit/rest/contextkeys"
)

const (
	RequestBodyMaxSize  = 64 * 1024 // 64KB
	ResponseBodyMaxSize = 64 * 1024 // 64KB

	notProvided = "not provided"
)

// LoggerConfig is parameters, that will be included in the log.
//
// WARN: If handler did not read request body, then request will be not logged, even if WithRequestBody is set.
type LoggerConfig struct {
	LogRequests            bool
	WithUserAgent          bool
	WithRequestBody        bool
	WithRequestBodyLength  bool
	WithRequestHeader      bool
	WithResponseBody       bool
	WithResponseBodyLength bool
	WithResponseHeader     bool
	WithUserID             bool
	WithDeviceID           bool
	WithSessionID          bool
}

var LoggerProdConfig = LoggerConfig{
	LogRequests:            true,
	WithUserAgent:          true,
	WithRequestBody:        false,
	WithRequestBodyLength:  true,
	WithRequestHeader:      false,
	WithResponseBody:       false,
	WithResponseBodyLength: true,
	WithResponseHeader:     false,
	WithUserID:             true,
	WithDeviceID:           true,
	WithSessionID:          true,
}

var LoggerDebugConfig = LoggerConfig{
	LogRequests:        true,
	WithUserAgent:      true,
	WithRequestBody:    false,
	WithRequestHeader:  false,
	WithResponseBody:   false,
	WithResponseHeader: false,
	WithUserID:         true,
	WithDeviceID:       true,
	WithSessionID:      true,
}

//nolint // no way to reduce complexity
func Logger(cfg LoggerConfig) func(c *gin.Context) {
	hiddenRequestHeaders := map[string]struct{}{
		"authorization": {},
		"cookie":        {},
		"set-cookie":    {},
		"x-auth-token":  {},
		"x-csrf-token":  {},
		"x-xsrf-token":  {},
	}
	hiddenResponseHeaders := map[string]struct{}{
		"set-cookie": {},
	}

	return func(c *gin.Context) {
		start := time.Now()
		path := c.Request.URL.Path
		query := c.Request.URL.RawQuery

		params := map[string]string{}
		for _, p := range c.Params {
			params[p.Key] = p.Value
		}

		// dump request body
		br := newBodyReader(c.Request.Body, RequestBodyMaxSize, cfg.WithRequestBody)
		c.Request.Body = br
		defer br.Close()

		// dump response body
		bw := newBodyWriter(c.Writer, ResponseBodyMaxSize, cfg.WithResponseBody)
		c.Writer = bw

		c.Next()

		status := c.Writer.Status()
		method := c.Request.Method
		host := c.Request.Host
		route := c.FullPath()
		end := time.Now()
		latency := end.Sub(start)
		userAgent := c.Request.UserAgent()
		ip := c.ClientIP()
		referer := c.Request.Referer()

		realIP := c.Request.Header.Get("X-Real-IP")

		var baseAttributes []any

		requestAttributes := defaultRequestAttributes(start, method, host, path, query, params, route, ip, referer)

		responseAttributes := defaultResponseAttributes(end, latency, status)

		// request body
		if cfg.WithRequestBodyLength {
			requestAttributes["length"] = br.bytes
		}

		if cfg.WithRequestBody {
			logger.Debug(c.Request.Context(), "request body", "body", br.body.String())
		}

		// request headers
		if cfg.WithRequestHeader {
			kv := make(map[string]any)

			for k, v := range c.Request.Header {
				if _, found := hiddenRequestHeaders[strings.ToLower(k)]; found {
					continue
				}
				kv[k] = v
			}

			requestAttributes["header"] = kv
		}

		if cfg.WithUserAgent {
			requestAttributes["user-agent"] = userAgent
		}

		// response body
		if cfg.WithResponseBodyLength {
			responseAttributes["length"] = bw.bytes
		}

		// response headers
		if cfg.WithResponseHeader {
			kv := make(map[string]any)

			for k, v := range c.Writer.Header() {
				if _, found := hiddenResponseHeaders[strings.ToLower(k)]; found {
					continue
				}
				kv[k] = v
			}

			responseAttributes["header"] = kv
		}

		if cfg.WithRequestBody {
			userID, ok := c.Request.Context().Value(contextkeys.UserIDCtx).(string)
			if !ok {
				userID = notProvided
			}
			baseAttributes = attributeutils.AddAttributePair(baseAttributes, logger.UserUUIDLabel, userID)
		}

		if cfg.WithUserID {
			userID, ok := c.Request.Context().Value(contextkeys.UserIDCtx).(string)
			if !ok {
				userID = notProvided
			}
			baseAttributes = attributeutils.AddAttributePair(baseAttributes, logger.UserUUIDLabel, userID)
		}

		if cfg.WithSessionID {
			sessionID, ok := c.Request.Context().Value(contextkeys.SessionIDCtx).(string)
			if !ok {
				sessionID = notProvided
			}
			baseAttributes = attributeutils.AddAttributePair(baseAttributes, logger.SessionIDLabel, sessionID)
		}

		if cfg.WithDeviceID {
			deviceID, ok := c.Request.Context().Value(contextkeys.DeviceIDCtx).(string)
			if !ok {
				deviceID = notProvided
			}
			baseAttributes = attributeutils.AddAttributePair(baseAttributes, logger.DeviceIDLabel, deviceID)
		}

		baseAttributes = append(baseAttributes, "status", status)

		var attributes []any
		attributes = append(attributes, baseAttributes...)
		attributes = attributeutils.AddAttributePair(attributes, "request", requestAttributes)
		attributes = attributeutils.AddAttributePair(attributes, "response", responseAttributes)

		if cfg.LogRequests {
			msg := method + " request handled"
			switch {
			case status >= 200 && status < 400:
				logger.Info(c.Request.Context(), msg, attributes...)
			case status >= 400 && status < 500:
				attributes = attributeutils.AddAttributePair(attributes, "error", c.Errors.Errors())
				logger.Warn(c.Request.Context(), msg, attributes...)
			case status >= 500:
				attributes = attributeutils.AddAttributePair(attributes, "error", c.Errors.Errors())
				logger.Error(c.Request.Context(), logger.P1, msg, attributes...)
			}

		}

		if cfg.WithResponseBody {
			logger.Debug(c.Request.Context(), "response body", "body", bw.body.String())
		}

		rest.HTTPRequestsTotalCounter.With(prometheus.Labels{
			"path":        path,
			"status_code": strconv.Itoa(status),
			"method":      method,
		}).Add(1)

		rest.HTTPRequestDurationSecondsHist.With(prometheus.Labels{
			"path":        path,
			"status_code": strconv.Itoa(status),
			"method":      method,
		}).Observe(latency.Seconds())

		rest.HTTPRequestWithIPCounter.With(prometheus.Labels{
			"status_code": strconv.Itoa(status),
			"ip":          ip,
		}).Add(1)

		if realIP != "" {
			rest.HTTPRequestWithRealIPCounter.With(prometheus.Labels{
				"status_code": strconv.Itoa(status),
				"ip":          realIP,
			}).Add(1)
		}
	}
}

func defaultRequestAttributes(start, method, host, path, query, params, route, ip, referer any) map[string]any {
	attrs := make(map[string]any)

	attrs["time"] = start
	attrs["method"] = method
	attrs["host"] = host
	attrs["path"] = path
	attrs["query"] = query
	attrs["params"] = params
	attrs["route"] = route
	attrs["ip"] = ip
	attrs["referer"] = referer

	return attrs
}

func defaultResponseAttributes(end, latency, status any) map[string]any {
	attrs := make(map[string]any)

	attrs["time"] = end
	attrs["latency"] = latency
	attrs["status"] = status

	return attrs
}
