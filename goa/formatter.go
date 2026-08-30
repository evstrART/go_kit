package dsl

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"strings"

	goahttp "goa.design/goa/v3/http"
	goa "goa.design/goa/v3/pkg"

	"github.com/evstrART/go_kit/goa/dsl"
	"github.com/evstrART/go_kit/logger"
	"github.com/evstrART/go_kit/web"
)

const (
	msgCodeKey = "msg_code"
	dataKey    = "data"
	metaKey    = "_meta"
)

func FormatError(ctx context.Context, err error) goahttp.Statuser { //nolint // false positive
	// Bad request handling(for example, if client doesn't set required body field)
	// According to documentation validation errors have type *goa.ServiceError
	goaError := &goa.ServiceError{}
	if errors.As(err, &goaError) {
		return invalidRequestError(goaError)
	}

	if goaerror, ok := err.(goa.GoaErrorNamer); ok {
		// Do we need this parsing? We already have defined dsl functions that create needed response body
		return parseGoaError(ctx, goaerror)
	}

	if os.Getenv("DEBUG") == "true" {
		return web.GoaErrorResponse(
			web.InternalErrorCode,
			http.StatusInternalServerError,
			web.ErrorPayload{
				Reason: "[debug] " + err.Error(),
			},
			nil,
		)
	}

	return web.GoaErrorResponse(
		dsl.InternalServerErrorCode, http.StatusInternalServerError, nil, nil,
	)
}

func invalidRequestError(goaerror *goa.ServiceError) goahttp.Statuser { //nolint // false positive
	var field string
	if goaerror.Field != nil {
		field = *goaerror.Field
	}
	switch goaerror.Name {
	// MissingField is the error name for missing field errors.
	case goa.MissingField:
		if isTokenMissingError(goaerror) {
			return web.GoaErrorResponse(
				web.TokenMissingCode,
				http.StatusUnauthorized,
				nil,
				nil,
			)
		}

		return web.GoaErrorResponse(
			dsl.BadRequestCode,
			http.StatusBadRequest,
			web.ErrorPayload{Reason: "missing required field: " + field},
			nil,
		)
	// InvalidFieldType is the error name for invalid field type errors.
	case goa.InvalidFieldType:
		return web.GoaErrorResponse(
			dsl.BadRequestCode,
			http.StatusBadRequest,
			web.ErrorPayload{
				Reason: fmt.Sprintf(`field %q has invalid type: %s`, field, goaerror.Message),
			},
			nil,
		)
	// InvalidFormat is the error name for invalid format errors.
	case goa.InvalidFormat:
		return web.GoaErrorResponse(
			dsl.BadRequestCode,
			http.StatusBadRequest,
			web.ErrorPayload{
				Reason: fmt.Sprintf(`field %q has invalid format: %s`, field, goaerror.Message),
			},
			nil,
		)
	// InvalidEnumValue is the error name for invalid enum value errors.
	case goa.InvalidEnumValue:
		return web.GoaErrorResponse(
			dsl.BadRequestCode,
			http.StatusBadRequest,
			web.ErrorPayload{
				Reason: fmt.Sprintf(`field %q is invalid enum value: %s`, field, goaerror.Message),
			},
			nil,
		)
	// InvalidPattern is the error name for invalid pattern errors.
	case goa.InvalidPattern:
		return web.GoaErrorResponse(
			dsl.BadRequestCode,
			http.StatusBadRequest,
			web.ErrorPayload{
				Reason: fmt.Sprintf(`field %q does not match the pattern: %s`, field, goaerror.Message),
			},
			nil,
		)
	// InvalidRange is the error name for invalid range errors.
	case goa.InvalidRange:
		return web.GoaErrorResponse(
			dsl.BadRequestCode,
			http.StatusBadRequest,
			web.ErrorPayload{
				Reason: fmt.Sprintf(`field %q does not meet the expected range: %s`, field, goaerror.Message),
			},
			nil,
		)
	// InvalidLength is the error name for invalid length errors.
	case goa.InvalidLength:
		return web.GoaErrorResponse(
			dsl.BadRequestCode,
			http.StatusBadRequest,
			web.ErrorPayload{
				Reason: fmt.Sprintf(`field %q has invalid length: %s`, field, goaerror.Message),
			},
			nil,
		)
	// UnsupportedMediaType is the error name returned by the Goa decoder
	// when the content type of the HTTP request body is not supported.
	case goa.UnsupportedMediaType:
		return web.GoaErrorResponse(
			dsl.BadRequestCode,
			http.StatusBadRequest,
			web.ErrorPayload{
				Reason: "unsupported media type: " + goaerror.Message,
			},
			nil,
		)
	default:
		r := web.GoaErrorResponse(
			dsl.BadRequestCode,
			http.StatusBadRequest,
			web.ErrorPayload{
				Reason: "invalid request data: " + goaerror.Message,
			},
			nil,
		)

		return r
	}
}

func parseGoaError(ctx context.Context, goaerror goa.GoaErrorNamer) goahttp.Statuser { //nolint // false positive
	stubHTTPStatus := http.StatusInternalServerError
	valueMap, err := mapToMapAny(goaerror)
	if err != nil {
		logger.Error(ctx, logger.P0, "error with parsing error data into map[]any: "+err.Error())

		return web.GoaErrorResponse(
			dsl.InternalServerErrorCode, stubHTTPStatus, nil, nil,
		)
	}

	msgCode, ok := valueMap[msgCodeKey].(string)
	if !ok {
		err = fmt.Errorf("invalid msg_code in error type: expected string but received %t", valueMap[msgCodeKey])
		logger.Error(ctx, logger.P0, err.Error())

		return web.GoaErrorResponse(
			dsl.InternalServerErrorCode, stubHTTPStatus, nil, nil,
		)
	}

	return web.GoaErrorResponse(
		msgCode, stubHTTPStatus, valueMap[dataKey], valueMap[metaKey],
	)
}

func mapToMapAny(v any) (map[string]any, error) {
	jsonBytes, err := json.Marshal(v)
	if err != nil {
		return nil, fmt.Errorf("error with marshaling value to JSON: %w", err)
	}

	var result map[string]any
	err = json.Unmarshal(jsonBytes, &result)
	if err != nil {
		return nil, fmt.Errorf("error with unmarshaling JSON to map: %w", err)
	}

	return result, nil
}

func isTokenMissingError(goaerror *goa.ServiceError) bool {
	errorMessage := goaerror.Message

	return strings.HasPrefix(errorMessage, `"access_token"`) &&
		strings.HasSuffix(errorMessage, "header")
}
