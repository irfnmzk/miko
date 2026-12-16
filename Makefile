DEV_HOME := $(CURDIR)/.dev

DESKTOP_TAGS := desktop,purego

RELEASE_TARGETS := linux/amd64 linux/arm64 darwin/amd64 darwin/arm64

.PHONY: dev check test gen build desktop desktop-dev web-install computer-image release miko-image

web-install:
	cd web && pnpm install --frozen-lockfile

dev:
	@mkdir -p $(DEV_HOME)
	@trap 'kill 0' EXIT; \
	MIKO_HOME=$(DEV_HOME) go run ./cmd/miko --built-in-computer --allow-host "$(MIKO_ALLOW_HOST)" --computer-image "$(MIKO_COMPUTER_IMAGE)" --allow-local-connections & \
	cd web && pnpm run dev

check:
	test -z "$$(gofmt -l cmd internal tools web)"
	go vet ./...
	go vet -tags $(DESKTOP_TAGS) ./...
	go tool staticcheck ./...
	go tool staticcheck -tags $(DESKTOP_TAGS) ./...
	go run ./tools/nocomment cmd internal tools web/src
	go tool tygo generate
	go run ./tools/imagetag
	git diff --exit-code -- web/src/api internal/computer/image_tag.go
	cd web && pnpm run check

test:
	go test -race ./...
	cd web && pnpm run test

gen:
	go tool tygo generate
	go run ./tools/imagetag

computer-image:
	docker build --file internal/computer/image/Dockerfile --build-arg MIKO_IMAGE_TAG=dev --tag miko-computer:dev .

build:
	cd web && pnpm run build
	CGO_ENABLED=0 go build -o bin/miko ./cmd/miko

desktop:
	cd web && pnpm run build
	CGO_ENABLED=0 go build -tags $(DESKTOP_TAGS) -o bin/miko-desktop ./cmd/miko-desktop

desktop-dev:
	@mkdir -p $(DEV_HOME)
	cd web && pnpm run build
	CGO_ENABLED=0 go run -tags $(DESKTOP_TAGS) ./cmd/miko-desktop --home $(DEV_HOME)

release:
	cd web && pnpm run build
	rm -rf bin/release
	for target in $(RELEASE_TARGETS); do \
		folder=bin/release/miko-$${target%/*}-$${target#*/}; \
		mkdir -p $$folder || exit 1; \
		CGO_ENABLED=0 GOOS=$${target%/*} GOARCH=$${target#*/} go build -trimpath -o $$folder/miko ./cmd/miko || exit 1; \
		tar -C $$folder -czf $$folder.tar.gz miko || exit 1; \
	done
	cd bin/release && sha256sum *.tar.gz > checksums.txt

miko-image: release
	docker build --file deploy/Dockerfile --tag miko:dev bin/release
