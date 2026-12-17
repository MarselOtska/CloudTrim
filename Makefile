.PHONY: setup dev seed reset-demo test check verify down
setup:
	pnpm install --frozen-lockfile
	pnpm build
dev:
	pnpm build
	go build -o dist-server .
	./dist-server
seed reset-demo:
	@echo "Use Reset demo in the workspace to restore the initial fixture and keep review history."
test:
	go test -race ./...
	pnpm test
check: test
	go vet ./...
	pnpm exec prettier --check web tests build.js
verify: check
	pnpm build
	git diff --exit-code -- docs
	go build -o dist-server .
	@set -e; tmp=$$(mktemp -d); ln -s "$$PWD/dist" "$$tmp/dist"; binary="$$PWD/dist-server"; cd "$$tmp"; "$$binary" & pid=$$!; trap 'kill $$pid 2>/dev/null || true' EXIT; cd - >/dev/null; sleep 1; kill -0 $$pid; pnpm e2e
down:
	@echo "Stop the foreground server with Ctrl+C."

.PHONY: package-scanner validate-infra
package-scanner:
	CGO_ENABLED=0 GOOS=linux GOARCH=arm64 go build -trimpath -ldflags="-s -w" -o infra/bootstrap ./cmd/scanner
	cd infra && zip -q -X scanner.zip bootstrap
validate-infra: package-scanner
	tofu -chdir=infra fmt -check
	tofu -chdir=infra init -backend=false
	tofu -chdir=infra validate
