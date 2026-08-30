package validation

import (
	"context"
	"io"
	"os"

	"goa.design/goa/v3/codegen"
	"goa.design/goa/v3/eval"

	"github.com/evstrART/go_kit/logger"
)

func addFinalizers(
	_ string,
	_ []eval.Root,
	files []*codegen.File,
) ([]*codegen.File, error) {
	for _, file := range files {
		file.FinalizeFunc = finalize
	}

	return files, nil
}

func finalize(path string) error {
	file, err := os.Open(path) //nolint:gosec // intentional
	if err != nil {
		logger.Error(
			context.Background(), logger.P0, "error with opening file: "+err.Error(),
			"file-path", path,
		)

		return err
	}
	defer file.Close() //nolint:errcheck // has no sense

	fileContent, err := io.ReadAll(file)
	if err != nil {
		logger.Error(
			context.Background(), logger.P0, "error with reading file: "+err.Error(),
			"file-path", path,
		)

		return err
	}

	err = file.Close()
	if err != nil {
		logger.Error(
			context.Background(), logger.P0, "error with closing: "+err.Error(),
			"file-path", path,
		)

		return err
	}

	newFileContent := replaceValidation(string(fileContent))

	err = os.WriteFile(path, []byte(newFileContent), 0644) //nolint:gosec // goa permissions
	if err != nil {
		logger.Error(
			context.Background(), logger.P0, "error with writing file: "+err.Error(),
			"file-path", path,
		)

		return err
	}

	return nil
}
