package audit

import (
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/evstrART/go_kit/rest/contextkeys"
)

// LogGin writes a user-activity audit record from a Gin handler.
// User identity (userID, deviceID, sessionID) is extracted from c.Keys automatically.
func LogGin(c *gin.Context, msg string, args ...any) {
	args = append([]any{
		UserIDLabel, ginString(c, string(contextkeys.UserIDCtx)),
		DeviceIDLabel, ginString(c, string(contextkeys.DeviceIDCtx)),
		SessionIDLabel, ginString(c, string(contextkeys.SessionIDCtx)),
		IPLabel, strings.Clone(c.ClientIP()),
	}, args...)
	log.prepare().Sugar().Infow(msg, args...)
}

func ginString(c *gin.Context, key string) string {
	raw, ok := c.Get(key)
	if !ok {
		return "n/a"
	}

	s, ok := raw.(string)
	if !ok || s == "" {
		return "n/a"
	}

	return s
}
