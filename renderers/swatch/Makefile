GO ?= go
GOFMT ?= gofmt
PYTHON ?= python3
IMAGE ?= arprt-renderer-swatch:dev
VERSION ?= dev
REVISION ?= unknown
FONT_FILE ?=
FONT_LICENSE ?=
export FONT_FILE FONT_LICENSE

.PHONY: setup build check image container-check

setup:
	$(GO) mod download
	$(GO) mod verify

build:
	mkdir -p dist
	@if [ -n "$$FONT_FILE" ]; then \
		CGO_ENABLED=0 $(PYTHON) build_custom_font.py "$(GO)" "$$FONT_FILE"; \
	else \
		CGO_ENABLED=0 $(GO) build -mod=readonly -trimpath -ldflags="-s -w" -o dist/renderer .; \
	fi

check:
	test -z "$$($(GOFMT) -l *.go)"
	$(GO) vet ./...
	$(GO) test -mod=readonly ./...
	$(PYTHON) -m unittest -v test_release

image:
	docker build --provenance=false --build-arg VERSION=$(VERSION) --build-arg REVISION=$(REVISION) --build-arg FONT_FILE --build-arg FONT_LICENSE -t $(IMAGE) -f Dockerfile ../..

container-check:
	$(PYTHON) check_container.py --image $(IMAGE)
