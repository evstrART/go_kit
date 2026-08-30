package alko

import (
	"github.com/gin-gonic/gin"
	"github.com/gofiber/fiber/v2"

	goahttp "goa.design/goa/v3/http"

	"github.com/evstrART/go_kit/rest"
)

type router struct {
	engine *gin.Engine
}

func newRouter(e *gin.Engine) rest.Router {
	return router{engine: e}
}

func (r router) Gin() *gin.Engine {
	return r.engine
}

func (r router) Fiber() *fiber.App {
	panic("fiber is unsupported")
}

func (r router) GoaMuxer() goahttp.ResolverMuxer {
	panic("goa muxer is unsupported")
}
