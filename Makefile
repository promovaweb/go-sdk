.PHONY: modules test vet fmt

MODULES := $(shell find . -name 'go.mod' -not -path './.git/*' -exec dirname {} \; | sort)

modules:
	@if [ -z "$(MODULES)" ]; then \
		echo "No Go modules found."; \
	else \
		for mod in $(MODULES); do echo "$$mod"; done; \
	fi

test:
	@if [ -z "$(MODULES)" ]; then \
		echo "No Go modules to test."; \
	else \
		for mod in $(MODULES); do \
			echo "==> go test -race ./... ($$mod)"; \
			(cd "$$mod" && go test -race ./...) || exit 1; \
		done; \
	fi

vet:
	@if [ -z "$(MODULES)" ]; then \
		echo "No Go modules to vet."; \
	else \
		for mod in $(MODULES); do \
			echo "==> go vet ./... ($$mod)"; \
			(cd "$$mod" && go vet ./...) || exit 1; \
		done; \
	fi

fmt:
	@files=$$(find . -name '*.go' -not -path './.git/*'); \
	if [ -z "$$files" ]; then \
		echo "No Go files to format."; \
	else \
		gofmt -w $$files; \
	fi
