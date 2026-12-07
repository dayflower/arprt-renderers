# Swatch development

## README sample

From this renderer directory, render the built-in colors and the Spectra 6
reference palette with the default font:

```sh
make build
dist/renderer --context examples/context.json --config fixtures/config.json \
  --output examples/sample-en.png
```

## Local rendering

```sh
make -C renderers/swatch setup
make -C renderers/swatch build
renderers/swatch/dist/renderer --config /absolute/config.json \
  --context /absolute/context.json --output /absolute/output.png
```

Setup downloads the pinned Go modules, including the Go Bold font from
`golang.org/x/image`. Go 1.27.3 is pinned in this renderer's module. See [optional build-time fonts](custom-fonts/README.md)
for `FONT_FILE` and image packaging. See the
[specification](SPEC.md) for configuration and image behavior.

## Job contract

`--config` is required. `--context` defaults to `/arprt/context.json` and
`--output` defaults to `/arprt/output.png`. The CLI accepts the old webcappi
options as deprecated no-ops so existing Screen arguments continue to work.

Render Context v1 requires a nonempty `device.name` and physical 800 × 480
`gray4` or `spectra6` target. Clockwise rotation 0/90/180/270 defaults to zero.
Swatch draws to a 480 × 800 upright canvas for 90/270 and to 800 × 480 for
0/180, with white pixels outside the optional upright safe area. It then rotates
the canvas once and writes a physical 800 × 480 opaque RGB PNG. ARPRT owns
palette conversion, dithering and overlays.

A unique `.swatch-*.tmp` sibling is atomically renamed after success. Errors and
cancellation preserve the previous output. The scratch runtime needs write
access only to the output parent and runs without network access or runtime
installation.

## Build, validation and distribution

```sh
make check
make -C renderers/swatch image
make -C renderers/swatch container-check
```

The container checker mounts a separate exported static test binary into the
exact production image under network-none, UID/GID 1000, read-only root, dropped
capabilities and no privilege escalation. Tests cover the default and custom
CLI paths, legacy arguments, both palettes, all rotations, output preservation
and cancellation. The raster matrix checks exact tile colors, white margins,
outlines, gaps and insufficient safe areas. Caption tests cover Unicode input,
fitting, ellipsis and fallback for missing glyphs. See [the validation record](VALIDATION.md)
for build, architecture, cluster and physical-display evidence.

Normal CI calls `check-swatch.yaml`. Independent `swatch/vMAJOR.MINOR.PATCH`
releases call only Swatch checks and publish the tested native amd64/arm64
images to `ghcr.io/dayflower/arprt-renderer-swatch` without rebuilding.
