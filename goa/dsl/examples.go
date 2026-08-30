package dsl

import (
	"context"
	"crypto/sha512"
	"encoding/hex"
	"encoding/json"

	"goa.design/goa/v3/expr"

	"github.com/evstrART/go_kit/logger"
	"github.com/evstrART/go_kit/web"
)

type ResponseExample struct {
	Description string
	// TODO: may be add name? now msg_code is exapmle name
	MsgCode string
	Data    expr.DataType // or we can simplify this logic and use just map[string]any
	Meta    expr.DataType
}

// because of goa, types has no attributes in api layer , and [extractExamples]
// If I am not mistaken, Goa flow: API -> types -> Service ...
// So, types are not completed yet when [InitCommonErrors] is called  and they
// have no attributes. We can not use examples from type declaration on API layer
//
// Also, I could not find a way how we can rewrite exmaples that was defined in
// API layer. Hence, we are not able to rewrite examples for errors in
// [InitCommonErrors]
var (
	badRequestExample = map[string]any{
		"status":   web.ERROR,
		"msg_code": BadRequestCode,
		"data": map[string]any{
			"reason": "bad request",
		},
	}
	validationErrorExample = map[string]any{
		"status":   web.ERROR,
		"msg_code": ValidationErrorCode,
		"data": map[string]any{
			"errors": []map[string]any{
				{"tag": "tag1", "field": "field1", "param": "param1"},
				{"tag": "tag2", "field": "field2", "param": "param2"},
			},
		}}
	internalServerExample = map[string]any{
		"status":   web.ERROR,
		"msg_code": InternalServerErrorCode,
	}
	baseAuthErrorExamples = []ResponseExample{
		{MsgCode: web.TokenMissingCode},
		{MsgCode: web.UnauthorizedCode},
		{MsgCode: web.TokenWasExpiredCode},
		{MsgCode: web.InactiveTokenCode},
		{MsgCode: web.BadTokenCode},
	}
)

var (
	BadRequestExample = ResponseExample{
		MsgCode: BadRequestCode,
		Data:    ErrorPayload(""),
		Meta:    PaginationBody,
	}
	ValidationErrorExample = ResponseExample{
		MsgCode: ValidationErrorCode,
		Data:    ValidationErrorPayload,
	}
	InternalServerExample = ResponseExample{
		MsgCode: InternalServerErrorCode,
	}
)

type MapExample map[string]any

func (me MapExample) Kind() expr.Kind {
	// I don't know is it right
	return expr.MapKind
}

// Name returns the type name.
func (me MapExample) Name() string {
	return "map-example"
}

// IsCompatible checks whether val has a Go type that is compatible with the data
// type.
func (me MapExample) IsCompatible(any) bool {
	// [MapExample] is the type just for example generation, it is not complatible
	// with any other type
	return false
}

// Example generates a pseudo-random value using the given random generator.
func (me MapExample) Example(*expr.ExampleGenerator) any {
	return me
}

// Hash returns a unique hash value for the instance of the type.
func (me MapExample) Hash() string {
	meBytes, err := json.Marshal(me)
	if err != nil {
		logger.Fatal(
			context.Background(), "error with json marshaling: "+err.Error(),
		)
	}

	hash := sha512.Sum512(meBytes)

	return string(hex.EncodeToString(hash[:]))
}
