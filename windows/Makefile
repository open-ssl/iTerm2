.PHONY: help windows frontend test clean
help: ## List targets
	@grep -E '^[a-z]+:.*##' Makefile | sed 's/:.*## /  /'
frontend: ## Build the UI
	cd frontend && pnpm install && pnpm build
test: ## Go + UI tests
	go test ./internal/... && cd frontend && pnpm test
windows: frontend ## Cross-build Windows x64: dist-windows/iTerm2-Setup.exe (or a zip without makensis)
	./scripts/windows-package.sh
clean: ## Remove build output
	rm -rf dist-windows frontend/dist frontend/node_modules
