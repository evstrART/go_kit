package dsl

import (
	"goa.design/goa/v3/expr"

	. "goa.design/goa/v3/dsl"

	"github.com/evstrART/go_kit/web"
)

var WebResponse = Type("web_response", func() {
	Meta("struct:pkg:path", "types")

	Attribute("status", String, func() {
		Meta("struct:field:type", "web.Status", "github.com/evstrART/go_kit/web")
		// Idk why but Goa wants here string, not web.Status on generation stage
		JSONTag("status")
		Example(string(web.OK))
	})

	Attribute("msg_code", String, func() {
		Description("Message code of response")
		JSONTag("msg_code")
		Example("msg_code")
	})

	Attribute("data", Any, func() {
		Description("Response payload")
		JSONTag("data,omitempty")
		DisableAutoExample()
	})

	Attribute("_meta", Any, func() {
		Description("Meta information for response")
		JSONTag("_meta,omitempty")
		DisableAutoExample()
	})

	Required("status", "msg_code")
})

var msgCodeExamples = make(map[string]any)

func OKResponse(responseExamples ...ResponseExample) {
	Result(WebResponse, func() {
		for _, responseExample := range responseExamples {
			Example(responseExample.MsgCode, func() {
				Description(responseExample.Description)

				value := map[string]any{
					"status":   string(web.OK),
					"msg_code": responseExample.MsgCode,
				}

				if responseExample.Data != nil {
					value["data"] = responseExample.Data.Example(expr.NewRandom("seed"))
				}
				if responseExample.Meta != nil {
					value["_meta"] = responseExample.Meta.Example(expr.NewRandom("seed"))
				}

				Value(value)
				msgCodeExamples[responseExample.MsgCode] = value
			})
		}
	})
}

func SuccessStatus(status int, msgCode string) {
	Response(status, func() {
		Body(func() {
			Extend(WebResponse)
			Attribute("msg_code")
			Example(msgCodeExamples[msgCode])
		})
		Tag("msg_code", msgCode)
	})
}

// PaginationQuery is used for get pagination data from query
// Usage:
//
//	var myType = Type("type-name", func(){
//		PaginationQuery()
//	})
//
//	...
//
//	func GetUsers(ctx context.Context, res *types.GetUsersQuery) (*types.WebResponse, error) {
//		query := core.GetUsers{
//			Limit:  req.ConvertToPaginationQuery().GetLimit(),
//			Offset: req.ConvertToPaginationQuery().GetOffset(),
//		}
//
//		...
//	}
var PaginationQuery = func() {
	ConvertTo(web.PaginationQuery{})
	Attribute("page", Int, func() {
		Example(1)
		Default(1)
	})
	Attribute("limit", Int, func() {
		Example(1)
		Default(20)
	})
}

var PaginationBody = Type("pagination_body", func() {
	Meta("struct:pkg:path", "types")

	Attribute("total_count", Int, "Count of all entities", func() {
		Example(10)
	})
	Attribute("page_count", Int, "Count of all pages", func() {
		Example(10)
	})
	Attribute("current_page", Int, "Number of the current page", func() {
		Example(10)
	})
	Attribute("per_page", Int, "Number of entities on a single page", func() {
		Example(10)
	})

	Required("total_count", "page_count", "current_page", "per_page")
})
