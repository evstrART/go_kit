package mw

import (
	"context"

	"github.com/gin-gonic/gin"

	"github.com/evstrART/go_kit/logger"
)

func RequestID() func(c *gin.Context) {
	return func(c *gin.Context) {
		headers := c.Request.Header.Values("X-Request-Id")
		if len(headers) != 0 {
			c.Request = c.Request.WithContext(context.WithValue(c.Request.Context(), logger.RequestIDKey, headers[0]))
		}

		headers = c.Request.Header.Values("X-Trace-Id")
		if len(headers) != 0 {
			c.Request = c.Request.WithContext(context.WithValue(c.Request.Context(), logger.TraceIDKey, headers[0]))
		}

		headers = c.Request.Header.Values("X-Package-Id")
		if len(headers) != 0 {
			c.Request = c.Request.WithContext(context.WithValue(c.Request.Context(), logger.PackageIDKey, headers[0]))
		}

		c.Next()
	}
}
