package mw

import (
	"bytes"
	"io"

	"github.com/gin-gonic/gin"

	"github.com/evstrART/go_kit/logger"
)

// ContentLenDetector writes Content-Length to request if one is not set.
func ContentLenDetector(c *gin.Context) {
	if c.Request.ContentLength > 0 {
		c.Next()

		return
	}

	var bodyBytes []byte
	var err error
	if c.Request.Body != nil {
		bodyBytes, err = io.ReadAll(c.Request.Body)
		if err != nil {
			logger.Error(c.Request.Context(), logger.P0, "read request body", logger.ErrorLabel, err)
			c.Abort()

			return
		}
	}

	// Access Request Body
	_ = c.ShouldBindJSON(struct{}{}) //nolint // always success cause empty body

	c.Request.ContentLength = int64(len(bodyBytes))

	// Assign Back the request body
	c.Request.Body = io.NopCloser(bytes.NewBuffer(bodyBytes))
	c.Next()
}
