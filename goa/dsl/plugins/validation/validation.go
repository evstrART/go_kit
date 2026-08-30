package validation

import (
	"goa.design/goa/v3/codegen"
)

func init() {
	codegen.RegisterPluginLast(
		"remove-validation", // name
		"gen",               // cmd
		nil,                 // preparer func
		addFinalizers,       // generate func
	)
}
