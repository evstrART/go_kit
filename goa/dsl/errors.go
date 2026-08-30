package dsl

import (
	"context"

	"github.com/samber/lo"
	"goa.design/goa/v3/expr"

	. "goa.design/goa/v3/dsl"

	"github.com/evstrART/go_kit/logger"
	"github.com/evstrART/go_kit/web"
)

const (
	BadRequestCode          = "general_bad_request"
	ValidationErrorCode     = "general_validation_error"
	InternalServerErrorCode = "general_internal_server_error"
)

var (
	baseAuthCodes = []string{
		web.TokenMissingCode,
		web.UnauthorizedCode,
		web.TokenWasExpiredCode,
		web.BadTokenCode,
		web.InactiveTokenCode,
	}
)

const (
	ErrorNameBadRequest          = "bad_request"
	ErrorNameUnauthorized        = "unauthorized"
	ErrorNameForbidden           = "forbidden"
	ErrorNameNotFound            = "not_found"
	ErrorNameNotAcceptable       = "not_acceptable"
	ErrorNameConflict            = "conflict"
	ErrorNameValidationError     = "validation_error"
	ErrorNameInternalServerError = "internal_server_error"
)

func InitCommonErrors() {
	Error(ErrorNameBadRequest, WebError, func() {
		Example(badRequestExample)
	})
	Error(ErrorNameValidationError, WebError, func() {
		Example(validationErrorExample)
	})
	Error(ErrorNameInternalServerError, WebError, func() {
		Example(internalServerExample)
	})
}

func BindCommonErrors() {
	Response(ErrorNameBadRequest, StatusBadRequest)
	Response(ErrorNameValidationError, StatusUnprocessableEntity)
	Response(ErrorNameInternalServerError, StatusInternalServerError)
}

func CommonErrorResponse() {
	// according to comment in examples.go line 16, examples are useless and
	// has no effect here for predeclared errors
	ErrorResponse(ErrorNameBadRequest, "Bad request error", BadRequestExample)
	ErrorResponse(ErrorNameInternalServerError, "Internal server error", InternalServerExample)
}

// WebError is the clone of WebResponse with additional attribute "Err".
// We can use same type for error response because for Goa WebResponse in
// Error() and in Result() are different types so "WebResponse redecalred" error
// occurred
var WebError = Type("web_error", func() {
	Meta("struct:pkg:path", "types")

	Attribute("status", String, func() {
		Meta("struct:field:type", "web.Status", "github.com/evstrART/go_kit/web")
		JSONTag("status")
		Example(web.ERROR)
	})

	ErrorName("msg_code", String, func() {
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

var errorNameMap = map[string]string{}

func ErrorResponse(name, description string, responseExamples ...ResponseExample) {
	Error(name, WebError, func() {
		if description != "" {
			Description(description)
		}

		for _, responseExample := range responseExamples {
			errorNameMap[responseExample.MsgCode] = name
			Example(responseExample.MsgCode, func() {
				Description(responseExample.Description)

				value := map[string]any{
					"status":   web.ERROR,
					"msg_code": responseExample.MsgCode,
				}

				if responseExample.Data != nil {
					value["data"] = responseExample.Data.Example(expr.NewRandom("seed"))
				}
				if responseExample.Meta != nil {
					value["_meta"] = responseExample.Meta.Example(expr.NewRandom("seed"))
				}

				Value(value)
			})
		}
	})
	for _, exampe := range responseExamples {
		Error(exampe.MsgCode, WebError)
	}
}

var ErrorStatus = func(status int, msgCodes ...string) {
	if len(msgCodes) == 0 {
		logger.Fatal(context.Background(), "no msgCodes for error status")
	}
	for _, msgCode := range msgCodes {
		Response(msgCode, status)
	}
	Response(errorNameMap[msgCodes[0]], status)
}

var ErrorPayload = func(payload string) MapExample {
	if payload == "" {
		payload = "error occurred"
	}

	return MapExample(map[string]any{
		"reason": payload,
	})
}

var ValidationErrorPayload = Type("validation_error_payload", func() {
	Meta("struct:pkg:path", "types")

	Attribute("errors", ArrayOf(ValidationError), func() {
		Example("example of validation error payload", func() {
			Value([]map[string]any{
				{"tag": "tag1", "field": "field1", "param": "param1"},
				{"tag": "tag2", "field": "field2", "param": "param2"},
			})
		})
	})

	Required("errors")
})

var ValidationError = Type("validation_error", func() {
	Meta("struct:pkg:path", "types")

	Attribute("tag", String, func() {
		Example("tag")
	})
	Attribute("field", String, func() {
		Example("field")
	})
	Attribute("param", String, func() {
		Example("param")
	})

	Required("tag", "field", "param")
})

var ValidationErrorResponse = func() {
	ErrorResponse(
		ErrorNameValidationError, "invalid values of request payload", ValidationErrorExample,
	)
}
var ValidationErrorStatus = func() {
	ErrorStatus(StatusUnprocessableEntity, web.ValidationErrorCode)
}

// AuthErrorResponse provide examples for auth errors. Base examples can be
// overwritten by past examples with the same msg_codes
var AuthErrorResponse = func(responseExamples ...ResponseExample) {
	responseExamples = append(baseAuthErrorExamples, responseExamples...)
	ErrorResponse(
		ErrorNameUnauthorized,
		"unauthorized client",
		responseExamples...,
	)
}

var AuthErrorStatus = func(codes ...string) {
	authCodes := append(baseAuthCodes, codes...)
	uniqueAuthCodes := lo.Uniq(authCodes)

	if len(uniqueAuthCodes) != len(authCodes) {
		logger.Warn(
			context.Background(),
			"duplicate auth codes were provided. duplicates were removed",
			"initial-codes", authCodes,
			"unique-codes", uniqueAuthCodes,
		)
	}

	ErrorStatus(StatusUnauthorized, authCodes...)
}
