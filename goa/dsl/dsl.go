package dsl

import (
	"goa.design/goa/v3/expr"

	. "goa.design/goa/v3/dsl"

	"github.com/evstrART/go_kit/web"
)

var KCType = func(name string, args ...any) expr.UserType {
	var fn func()
	var fnIndex int
	var arg any

	// In Type only one argument can be func(), otherwise Type then throw error
	for fnIndex, arg = range args {
		if argFn, ok := arg.(func()); ok {
			fn = argFn

			break
		}
	}

	// function can be not provided, for example 'Type("users", ArrayOf(User))'
	if fn == nil {
		fn = func() {}
		fnIndex = len(args)
		args = append(args, fn)
	}

	args[fnIndex] = func() {
		Meta("struct:pkg:path", "types")
		Meta("type:generate:force")
		fn()
	}

	return Type(name, args...)
}

var KCService = func(name string, openapiTags []OpenapiTag, fns ...func()) *expr.ServiceExpr {
	return Service(name, func() {
		// I don't remember can we rewrite example defined on service layer or not,
		// if you prove if it is posible, I will add 400, 413, 415 and may be
		// something else
		//
		// I decided to use only internal server error for all methods because
		// I want to give ability to provide custom user's example on errors for
		// 400, 401 etc
		ErrorResponse(ErrorNameInternalServerError, "Server error", ResponseExample{
			MsgCode: web.InternalErrorCode,
		})

		HTTP(func() {
			for _, openapiTag := range openapiTags {
				Resource(openapiTag)
			}

			Response(ErrorNameInternalServerError, StatusInternalServerError)
		})

		for _, fn := range fns {
			fn()
		}
	})
}

var RequiredAttribute = func(name string, args ...any) {
	KCAttribute(name, args...)

	Required(name)
}

var KCAttribute = func(name string, args ...any) {
	var fn func()
	var fnIndex int
	var arg any

	// In Attribute only one argument can be func(), otherwise Attribute throw error
	for fnIndex, arg = range args {
		if argFn, ok := arg.(func()); ok {
			fn = argFn

			break
		}
	}

	// function can be not provided, for example 'Attribute("smth", Int)'
	if fn == nil {
		fn = func() {}
		fnIndex = len(args)
		args = append(args, fn)
	}

	args[fnIndex] = func() {
		JSONTag(name)
		Meta("struct:field:external", "-")

		fn()
	}

	Attribute(name, args...)
}

// TimeAttribute can not be used for path or query parameter, only in body
var TimeAttribute = func(name string, dsl ...func()) {
	KCAttribute(name, String, func() {
		Meta("struct:field:type", "time.Time", "time")
		Format(FormatDateTime)

		if len(dsl) != 0 {
			dsl[0]()
		}
	})
}

// UUIDAttribute can not be used for path or query parameter, only in body
var UUIDAttribute = func(name string, dsl ...func()) {
	KCAttribute(name, String, func() {
		Meta("struct:field:type", "uuid.UUID", "github.com/google/uuid")
		Format(FormatUUID)

		if len(dsl) != 0 {
			dsl[0]()
		}
	})
}

// RequiredTimeAttribute can not be used for path or query parameter, only in body
var RequiredTimeAttribute = func(name string, dsl ...func()) {
	RequiredAttribute(name, String, func() {
		Meta("struct:field:type", "time.Time", "time")
		Format(FormatDateTime)

		if len(dsl) != 0 {
			dsl[0]()
		}
	})
}

// RequiredUUIDAttribute can not be used for path or query parameter, only in body
var RequiredUUIDAttribute = func(name string, dsl ...func()) {
	RequiredAttribute(name, String, func() {
		Meta("struct:field:type", "uuid.UUID", "github.com/google/uuid")
		Format(FormatUUID)

		if len(dsl) != 0 {
			dsl[0]()
		}
	})
}
