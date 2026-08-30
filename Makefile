SED_INPLACE := sed -i
UNAME_S := $(shell uname -s)

ifeq ($(UNAME_S),Darwin)
 SED_INPLACE := sed -i ''
endif

# flags
TEST_FLAGS=-count=1

.PHONY: all lint fmt tests coverage

all:

lint:
	@golangci-lint --timeout=2m run

fmt:
	@golangci-lint fmt -v
	find . -name "*.go" -type f -exec $(SED_INPLACE) 's|// nolint|//nolint|g' {} +

tests:
	go test ${TEST_FLAGS} ./...

coverage:
	go test ${TEST_FLAGS} -coverprofile=coverage.out -v ./...
	go tool cover -html="coverage.out"

lint-all:
	$(MAKE) fmt
	$(MAKE) lint

lint-arch:
	go-arch-lint check
