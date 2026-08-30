## Small example of usage
### DSL:
```
package design

import (
	. "j/pkg/goa/dsl"

	. "goa.design/goa/v3/dsl"
)

const (
	pathPrefix = "example/api/v1"

	ConflictCode         = "example_conflict"
	ExampleNotFoundCode  = "example_not_found"
	ExampleReceivedCode  = "example_receive"
	ExamplesReceivedCode = "examples_receive"
)

var _ = API("example-api", func() {
	Title("Example API")
	Version("version")

	DisableAutoSummary()
	InitCommonErrors()

	HTTP(func() {
		Path(pathPrefix)
		BindCommonErrors()
	})

	Server("main", func() {
		Host("dev env", func() {
			URI("https://your-perfect-domain")
		})
	})
})

const (
	OpenapiTagExample = "example"
)

var _ = KCService(
	"service-name",
	[]OpenapiTag{
		{Tag: OpenapiTagExample},
	},
	ExampleMethods,
)

var ExampleMethods = func() {
	Method("update_exmpale", func() {
		Description("update example by id")

		Payload(ExampleUpdateRequest, func() {
			Description("New example. If some fields are not specified, they retain the old values")
		})

		OKResponse(ResponseExample{
			MsgCode: ExampleReceivedCode,
			Data:    ExampleInfo,
		})

		ErrorResponse(ConflictCode, "", ResponseExample{
			MsgCode: ConflictCode,
			Data:    ErrorPayload("conflict"),
		})
		ErrorResponse(
			"not_found",
			"",
			ResponseExample{
				MsgCode: ExampleNotFoundCode,
				Data:    ErrorPayload("bad request"),
			},
			ResponseExample{
				MsgCode: "imaging_smth_not_found_too",
				Data:    PaginationBody, // I am psycho
			},
		)

		// Examples here are useless. Read comment in examples.go line:16 for details
		ErrorResponse(ValidationErrorCode, "", ValidationErrorExample)

		HTTP(func() {
			PATCH("/examples/{example_id}")
			Response(StatusOK)

			ErrorStatus(StatusNotFound, ExampleNotFoundCode, "imaging_smth_not_found_too")

			Response(ConflictCode, StatusConflict)
			Resource(OpenapiTagExample)
		})
	})

	Method("get_examples", func() {
		Description("get examples")

		Summary("useful information")

		Payload(ExamplesGetRequest)

		OKResponse(ResponseExample{
			MsgCode: ExamplesReceivedCode,
			Data:    ExamplesInfo,
		})

		HTTP(func() {
			GET("/examples")
			Response(StatusOK)
			Resource("Resource")
		})
	})
}

var ExampleUpdateRequest = KCType("resource_update_request", func() {
	RequiredUUIDAttribute("example_id", String, func() { // from path
		Example("550e8400-e29b-41d4-a716-446655440000")
	})
	RequiredAttribute("ip", String, func() { // from body
		Format(FormatIP)
		Example("0.0.0.0")
	})
	RequiredAttribute("password", String, func() { // from body
		MinLength(8)
		Example("password")
	})

	Required("example_id")
})

var ExamplesGetRequest = KCType("resources_get_request", func() {
	PaginationQuery()
})

var ExamplesInfo = KCType("resourses_info", ArrayOf(ExampleInfo))

var ExampleInfo = KCType("resource_info", func() {
	RequiredUUIDAttribute("example_id", String, func() {
		Example("550e8400-e29b-41d4-a716-446655440000")
	})
	RequiredAttribute("ip", String, func() {
		Example("0.0.0.0")
	})
	RequiredAttribute("password", String, func() { // from body
		Example("password")
	})

	Required("example_id", "ip", "password")
})
```
