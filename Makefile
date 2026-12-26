.PHONY: help help-all check build test run install

.DEFAULT_GOAL := help

help:
	@echo "Usage: make [target]"
	@echo ""
	@echo "  check   - Full verification"
	@echo "  build   - Build CLI"
	@echo "  test    - Run tests"
	@echo "  run     - Run rcopy"
	@echo "  install - Install rcopy to ~/.local/bin"
	@echo ""
	@echo "Run 'make help-all' for the full list, including internal targets."

help-all:
	@echo "Public targets:"
	@echo "  check   - Full verification"
	@echo "  build   - Build CLI"
	@echo "  test    - Run tests"
	@echo "  run     - Run rcopy"
	@echo "  install - Install rcopy to ~/.local/bin"
	@echo ""
	@echo "Internal targets (typically called via check):"
	@echo "  (none)"

build:
	./bin/build.sh

test:
	./bin/test.sh

run:
	./bin/run.sh

install: build
	mkdir -p "$(HOME)/.local/bin"
	install -m 755 cmd/rcopy "$(HOME)/.local/bin/rcopy"

check: build test
	@echo "ALL CHECKS PASSED"
