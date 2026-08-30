package errorheader

import (
	"strings"

	"goa.design/goa/v3/codegen"
	"goa.design/goa/v3/eval"
)

func init() {
	codegen.RegisterPluginLast(
		"no-goa-error-header", // name
		"gen",                 // cmd
		nil,                   // preparer func
		removeGoaErrorHeader,  // generate func
	)
}

func removeGoaErrorHeader(
	_ string,
	_ []eval.Root,
	files []*codegen.File,
) ([]*codegen.File, error) {
	for _, file := range files {
		if strings.Contains(file.Path, "server") &&
			strings.Contains(file.Path, "encode_decode") {
			for _, section := range file.SectionTemplates {
				section.Source = strings.ReplaceAll(
					section.Source,
					`w.Header().Set("goa-error", res.GoaErrorName())`,
					`// w.Header().Set("goa-error", res.GoaErrorName()) // disabled by plugin`,
				)
			}
		}
	}

	return files, nil
}
