DEV_HOME := $(CURDIR)/.dev

.PHONY: dev check test gen build web-install

web-install:
	cd web && pnpm install --frozen-lockfile

dev:
	@mkdir -p $(DEV_HOME)
	@trap 'kill 0' EXIT; \
	MIKO_HOME=$(DEV_HOME) go run ./cmd/miko --allow-host "$(MIKO_ALLOW_HOST)" & \
	cd web && pnpm run dev

check:
	test -z "$$(gofmt -l cmd internal tools web)"
	go vet ./...
	go tool staticcheck ./...
	go run ./tools/nocomment cmd internal tools web/src
	go tool tygo generate
	git diff --exit-code -- web/src/api
	cd web && pnpm run check

test:
	go test -race ./...
	cd web && pnpm run test

gen:
	go tool tygo generate

build:
	cd web && pnpm run build
	CGO_ENABLED=0 go build -o bin/miko ./cmd/miko
