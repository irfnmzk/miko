DEV_HOME := $(CURDIR)/.dev

DESKTOP_TAGS := desktop,purego

COMPUTER_IMAGE := ghcr.io/irfnmzk/miko-computer

RELEASE_TARGETS := linux/amd64

DESKTOP_RELEASE_TARGETS := linux/amd64 windows/amd64

RELEASE_VERSION := $(shell git describe --tags --exact-match 2>/dev/null || echo v0.0.0)

PACKAGE_VERSION := $(RELEASE_VERSION:v%=%)

NFPM := github.com/goreleaser/nfpm/v2/cmd/nfpm@v2.49.1

ifdef CI
MOBILE_BUILD_LIMIT :=
MOBILE_GRADLE_FLAGS := --build-cache
else
MOBILE_BUILD_LIMIT := CMAKE_BUILD_PARALLEL_LEVEL=2 systemd-run --user --scope --quiet -p MemoryMax=6G -p CPUQuota=200% taskset -c 0,1 nice -n 19 ionice -c 3
MOBILE_GRADLE_FLAGS := --no-daemon --max-workers=2
endif

WAILS_FOLDER = $(shell go list -m -f '{{.Dir}}' github.com/wailsapp/wails/v3)

.PHONY: dev check test test-race gen build desktop desktop-dev web-install mobile-install mobile-apk mobile-dev-apk mobile-dev computer-image computer-image-publish release release-packages package-repository miko-image

web-install:
	cd web && pnpm install --frozen-lockfile

mobile-install:
	cd mobile && pnpm install --frozen-lockfile

mobile-apk:
	cd mobile && npx expo prebuild --clean --platform android --no-install
	cd mobile/android && $(MOBILE_BUILD_LIMIT) ./gradlew assembleRelease $(MOBILE_GRADLE_FLAGS)
	@mkdir -p bin
	cp mobile/android/app/build/outputs/apk/release/app-release.apk bin/miko-android.apk

mobile-dev-apk:
	cd mobile && MIKO_APP_VARIANT=development npx expo prebuild --clean --platform android --no-install
	cd mobile/android && $(MOBILE_BUILD_LIMIT) ./gradlew assembleDebug $(MOBILE_GRADLE_FLAGS)
	@mkdir -p bin
	cp mobile/android/app/build/outputs/apk/debug/app-debug.apk bin/miko-android-dev.apk

mobile-dev:
	adb reverse tcp:8081 tcp:8081
	cd mobile && MIKO_APP_VARIANT=development EXPO_NO_TYPESCRIPT_SETUP=1 npx expo start --dev-client --localhost

dev:
	@mkdir -p $(DEV_HOME)
	@trap 'kill 0' EXIT; \
	MIKO_HOME=$(DEV_HOME) go run ./cmd/miko --local-machine --allow-host "$(MIKO_ALLOW_HOST)" --computer-image "$(MIKO_COMPUTER_IMAGE)" --allow-local-connections & \
	cd web && pnpm run dev

check:
	test -z "$$(gofmt -l cmd internal tools web)"
	go vet ./...
	go vet -tags $(DESKTOP_TAGS) ./...
	go tool staticcheck ./...
	go tool staticcheck -tags $(DESKTOP_TAGS) ./...
	go run ./tools/nocomment cmd internal tools web/src mobile/src
	go run ./tools/typescale web/src
	go tool tygo generate
	go run ./tools/imagetag
	git diff --exit-code -- web/src/api internal/computer/image_tag.go
	cd web && pnpm run check
	cd mobile && pnpm run check

test:
	go test ./...
	cd web && pnpm run test
	cd mobile && pnpm run test

test-race:
	go test -race ./...

gen:
	go tool tygo generate
	go run ./tools/imagetag

catalog:
	go run ./tools/modelcatalog

computer-image:
	docker build --file internal/computer/image/Dockerfile --build-arg MIKO_IMAGE_TAG=dev --tag miko-computer:dev .

computer-image-publish:
	go run ./tools/imagetag
	git diff --exit-code -- internal/computer/image_tag.go
	@tag=$$(go run ./tools/imagetag -print); \
	if docker manifest inspect $(COMPUTER_IMAGE):$$tag > /dev/null 2>&1; then \
		echo "$(COMPUTER_IMAGE):$$tag is already published"; \
		exit 0; \
	fi; \
	docker build --platform linux/amd64 --file internal/computer/image/Dockerfile --build-arg MIKO_IMAGE_TAG=$$tag --tag $(COMPUTER_IMAGE):$$tag --tag $(COMPUTER_IMAGE):latest . || exit 1; \
	docker push $(COMPUTER_IMAGE):$$tag || exit 1; \
	docker push $(COMPUTER_IMAGE):latest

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
	for target in $(DESKTOP_RELEASE_TARGETS); do \
		os=$${target%/*}; arch=$${target#*/}; \
		name=miko-desktop-$$os-$$arch; \
		if [ $$os = windows ]; then \
			CGO_ENABLED=0 GOOS=$$os GOARCH=$$arch go build -trimpath -tags $(DESKTOP_TAGS) -ldflags -H=windowsgui -o bin/release/$$name.exe ./cmd/miko-desktop || exit 1; \
		else \
			mkdir -p bin/release/$$name || exit 1; \
			CGO_ENABLED=0 GOOS=$$os GOARCH=$$arch go build -trimpath -tags $(DESKTOP_TAGS) -o bin/release/$$name/miko-desktop ./cmd/miko-desktop || exit 1; \
			tar -C bin/release/$$name -czf bin/release/$$name.tar.gz miko-desktop || exit 1; \
		fi; \
	done
	$(MAKE) release-packages
	cd bin/release && sha256sum *.tar.gz *.exe *.deb *.rpm > checksums.txt

release-packages:
	MIKO_PACKAGE_VERSION=$(PACKAGE_VERSION) go run $(NFPM) package --config deploy/linux/nfpm.yaml --packager deb --target bin/release/miko-desktop_$(PACKAGE_VERSION)_amd64.deb
	MIKO_PACKAGE_VERSION=$(PACKAGE_VERSION) go run $(NFPM) package --config deploy/linux/nfpm.yaml --packager rpm --target bin/release/miko-desktop-$(PACKAGE_VERSION).x86_64.rpm
	makensis -V2 -NOCD \
		-DVERSION=$(PACKAGE_VERSION) \
		-DBINARY=$(CURDIR)/bin/release/miko-desktop-windows-amd64.exe \
		-DICON=$(CURDIR)/deploy/windows/miko.ico \
		-DWEBVIEW2_SETUP=$(WAILS_FOLDER)/internal/commands/webview2/MicrosoftEdgeWebview2Setup.exe \
		-DOUTPUT=$(CURDIR)/bin/release/miko-setup-windows-amd64.exe \
		deploy/windows/installer.nsi

package-repository:
	deploy/linux/package-repository.sh bin/release bin/package-repository

miko-image: release
	docker build --file deploy/Dockerfile --tag miko:dev bin/release
