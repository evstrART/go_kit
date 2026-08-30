package rest

import (
	"github.com/gin-gonic/gin"
	"github.com/gofiber/fiber/v2"

	goahttp "goa.design/goa/v3/http"

	"github.com/evstrART/go_kit/rest"
)

type router struct {
	mux goahttp.ResolverMuxer
}

func newRouter(mux goahttp.ResolverMuxer) rest.Router {
	return &router{
		mux: mux,
	}
}

func (r router) Gin() *gin.Engine {
	panic("gin is unsupported")
}

func (r router) Fiber() *fiber.App {
	panic("fiber is unsupported")
}

func (r router) GoaMuxer() goahttp.ResolverMuxer {
	return r.mux
}
