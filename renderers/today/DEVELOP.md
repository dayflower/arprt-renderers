# Today development

## README sample

From this renderer directory, prepare the default fonts and render the English
date with the clock fixed to November 7, 2026 in Tokyo:

```sh
make setup
ARPRT_SAMPLE_OUTPUT=examples/sample-en.png \
go test -run '^TestExportReadmeSample$' -count=1
```

## Local rendering

```sh
make -C renderers/today setup
make -C renderers/today build
renderers/today/dist/renderer --context /absolute/context.json --output /absolute/output.png
```

`--context` defaults to `/arprt/context.json` and `--output` to
`/arprt/output.png`. Omit `--config` to use the default English display for
Asia/Tokyo. Use `--config /absolute/config.json` to customize the date.

## Job contract

Render Context v1 must specify a device name and a physical 800 × 480
`gray4` or `spectra6` target. Today accepts 0°, 90°, 180° and 270° clockwise
rotation. The logical canvas is 480 × 800 at 90° and 270°. Safe-area insets
use this upright logical coordinate system. Today rotates once after drawing
and writes an opaque 8-bit RGB PNG at physical 800 × 480. ARPRT handles
palette conversion, dithering and overlays.

A temporary sibling is renamed over the output only after successful encoding.
Render failures and cancellation before replacement preserve the previous
image. The scratch image runs as UID/GID 1000 with a read-only root and needs
write access only to the output's parent directory.

## Build, validation and distribution

```sh
make -C renderers/today setup
make check
make -C renderers/today image
make -C renderers/today container-check
```

Setup prepares and SHA-256 verifies the pinned upstream assets with the same
script that runs during the Docker build. Run setup again after changing the
custom fonts. See [VALIDATION.md](VALIDATION.md) for repeatable preview checks
and the recorded validation scope.

Normal CI calls [check-today.yaml](../../.github/workflows/check-today.yaml).
An independent `today/vMAJOR.MINOR.PATCH` release verifies Today and publishes
the exact tested native Linux amd64 and arm64 images as
`ghcr.io/dayflower/arprt-renderer-today`.
See the [release guide](../../notes/RELEASE.md) for the release coordinator.
