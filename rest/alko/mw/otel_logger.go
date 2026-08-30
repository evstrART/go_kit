package mw

import (
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/metric"

	"github.com/evstrART/go_kit/logger"
	"github.com/evstrART/go_kit/rest"
	"github.com/evstrART/go_kit/rest/attributeutils"
	"github.com/evstrART/go_kit/rest/contextkeys"
)

func OTelLogger(cfg LoggerConfig) func(c *gin.Context) { //nolint // no way to reduce complexity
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
		defer br.Close() //nolint // force close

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

		if cfg.WithDeviceID {
			deviceID, ok := c.Request.Context().Value(contextkeys.DeviceIDCtx).(string)
			if !ok {
				deviceID = notProvided
			}
			baseAttributes = attributeutils.AddAttributePair(baseAttributes, logger.DeviceIDLabel, deviceID)
		}

		if cfg.WithSessionID {
			sessionID, ok := c.Request.Context().Value(contextkeys.SessionIDCtx).(string)
			if !ok {
				sessionID = notProvided
			}
			baseAttributes = attributeutils.AddAttributePair(baseAttributes, logger.SessionIDLabel, sessionID)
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

		httpAttrs := []attribute.KeyValue{
			attribute.String("path", path),
			attribute.String("status_code", strconv.Itoa(status)),
			attribute.String("method", method),
		}

		rest.HTTPReqTotalCounter.Add(c.Request.Context(), 1,
			metric.WithAttributes(httpAttrs...),
		)

		rest.HTTPReqDurationSecondsHist.Record(c.Request.Context(), latency.Seconds(),
			metric.WithAttributes(httpAttrs...),
		)

		rest.HTTPReqWithIPCounter.Add(c.Request.Context(), 1,
			metric.WithAttributes(
				attribute.String("status_code", strconv.Itoa(status)),
				attribute.String("ip", ip),
			),
		)

		if realIP != "" {
			rest.HTTPReqWithRealIPCounter.Add(c.Request.Context(), 1,
				metric.WithAttributes(
					attribute.String("status_code", strconv.Itoa(status)),
					attribute.String("ip", realIP),
				),
			)
		}
	}
}
