package dsl

import . "goa.design/goa/v3/dsl"

type OpenapiTag = string

// Resource set openapi tag in OpenAPI specification
// Tags are defined on services and used by methods
var Resource = func(name string) {
	Meta("openapi:tag:" + name)
}

// ResourceDescription set description for tag
var ResourceDescription = func(tagName, description string) {
	Meta("openapi:tag:"+tagName+":desc", description)
}

// DisableAutoSummary disables auto summary generation
var DisableAutoSummary = func() {
	Meta("openapi:summary", "")
}

// DisableAutoExample disables goa random example generation
var DisableAutoExample = func() {
	Meta("openapi:example", "false") // disable random example generation
}

// Summary adds 'summary' field in swagger specification. The special value "{path}"
// is replaced with the method HTTP path. Applicable to methods or to API
var Summary = func(summary string) {
	Meta("openapi:summary", summary)
}

// FieldTag adds tag for the generated struct FieldTag. Tag name is the part
// before collon in struct tag, tag value is the value in ""
//
// Usage:
//
//	Attribute("device_id", String, func(){
//		FieldTag("json", "device_id,omitempty")
//	})
var FieldTag = func(tagName, tagValue string) {
	Meta("struct:tag:"+tagName, tagValue)
}

// JSONTag is wrapper for FieldTag("json", ...)
var JSONTag = func(tagValue string) {
	FieldTag("json", tagValue)
}

var JWTToken = func() {
	Token("access_token", String, func() {
		Example("string")
		Meta("struct:field:external", "-")
	})

	Required("access_token")
}

var JWTTokenHeader = func() {
	Header("access_token:Authorization")
}
