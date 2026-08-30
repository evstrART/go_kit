package audit

import (
	"strings"

	"github.com/gofiber/fiber/v2"

	"github.com/evstrART/go_kit/rest/contextkeys"
)

// LogFiber writes a user-activity audit record from a Fiber handler.
// User identity (userID, deviceID, sessionID) is extracted from c.Locals automatically.
func LogFiber(c *fiber.Ctx, msg string, args ...any) {
	args = append([]any{
		UserIDLabel, localString(c, contextkeys.UserIDCtx),
		DeviceIDLabel, localString(c, contextkeys.DeviceIDCtx),
		SessionIDLabel, localString(c, contextkeys.SessionIDCtx),
		IPLabel, strings.Clone(c.IP()),
	}, args...)
	log.prepare().Sugar().Infow(msg, args...)
}

func localString(c *fiber.Ctx, key any) string {
	v, ok := c.Locals(key).(string)
	if !ok || v == "" {
		return "n/a"
	}

	return v
}
