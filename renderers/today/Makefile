GO ?= go
GOFMT ?= gofmt
PYTHON ?= python3
IMAGE ?= arprt-renderer-today:dev
VERSION ?= dev
REVISION ?= unknown
FONT_MANIFEST ?=
export FONT_MANIFEST

.PHONY: setup build check image container-check

setup:
	$(GO) mod download
	$(GO) mod verify
	$(PYTHON) prepare_assets.py --font-manifest "$$FONT_MANIFEST"

build:
	mkdir -p dist
	CGO_ENABLED=0 $(GO) build -mod=readonly -trimpath -ldflags="-s -w" -o dist/renderer .

check:
	test -z "$$($(GOFMT) -l *.go)"
	$(GO) vet -mod=readonly ./...
	$(GO) test -mod=readonly ./...
	$(PYTHON) -m unittest -v test_prepare_assets test_release

image:
	docker build --provenance=false --build-arg VERSION=$(VERSION) --build-arg REVISION=$(REVISION) --build-arg FONT_MANIFEST -t $(IMAGE) -f Dockerfile ../..

container-check:
	$(PYTHON) check_container.py --image $(IMAGE) --font-manifest "$$FONT_MANIFEST"
