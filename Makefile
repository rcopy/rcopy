.PHONY: help help-all check build test run

.DEFAULT_GOAL := help

help:
	@echo "Usage: make [target]"
	@echo ""
	@echo "  check   - Full verification"
	@echo "  build   - Build all packages"
	@echo "  test    - Run tests without cache"
	@echo "  run     - Run rcopy"
	@echo ""
	@echo "Run 'make help-all' for the full list, including internal targets."

help-all:
	@echo "Public targets:"
	@echo "  check   - Full verification"
	@echo "  build   - Build all packages"
	@echo "  test    - Run tests without cache"
	@echo "  run     - Run rcopy"
	@echo ""
	@echo "Internal targets (typically called via check):"
	@echo "  (none)"

build:
	./bin/build.sh

test:
	./bin/test.sh

run:
	./bin/run.sh

check: build test
	@echo "ALL CHECKS PASSED"
