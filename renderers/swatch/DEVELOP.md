# Swatch development

## Local rendering

```sh
make -C renderers/swatch setup
make -C renderers/swatch build
renderers/swatch/dist/renderer --config /absolute/config.json \
  --context /absolute/context.json --output /absolute/output.png \
  --webcappi-url http://localhost:8080
```

See the [specification](SPEC.md) for example configurations.

## Job and capture contract

`--config` and `--webcappi-url` are required. `--context` defaults to
`/arprt/context.json`, and `--output` to `/arprt/output.png`.
`--webcappi-token-file` optionally reads a bounded Bearer token file once.
Projected-volume symlinks are supported. Capture URLs must be absolute HTTP(S)
without userinfo, query or fragment. Redirects are rejected. Notes and labels
are sent to the trusted capture service; input paths, text and credentials are
not logged.

Render Context v1 requires a nonempty `device.name` and physical 800 × 480
`gray4`/`spectra6` target. Clockwise rotation 0/90/180/270 defaults to zero;
90/270 capture a 480 × 800 logical viewport. Output remains physical 800 × 480,
8-bit opaque RGB. Optional `renderTarget.safeAreaInsets` uses upright logical
coordinates; pixels outside the safe area remain white. ARPRT owns final
palette conversion, dithering and overlays.

Capture POSTs UTF-8 HTML to `/capture` with `html_mode=file`, exact logical
dimensions and `ready_selector=#swatch-ready`, using the default browser
profile. Capture shares a 40-second budget and retries 503/504 once within a
total 60-second execution deadline. PNG size, CRCs, static-image structure,
decoding and dimensions are validated before rotation/encoding. A unique
`.swatch-*.tmp` sibling is atomically renamed after success; errors and
cancellation preserve the previous output. The scratch runtime needs write
access only to the output parent; no browser, shell, compiler, runtime
installation or writable `/tmp` is needed.

## Build, validation and distribution

```sh
make check
make -C renderers/swatch image
make -C renderers/swatch container-check
```

The container checker mounts a separate exported static test binary into the
exact production image under network-none, UID/GID 1000, read-only root, dropped
capabilities and no privilege escalation. It exercises the shipped CLI, default
and custom paths, palettes, rotations, input/capture failures and SIGTERM.

Optional browser/layout checks require a separately operated local webcappi:

```sh
cd renderers/swatch
SWATCH_WEBCAPPI=http://127.0.0.1:8080 SWATCH_LAYOUT_DIR=/tmp/swatch-layouts \
  go test -run '^TestBrowserLayouts$' -v -timeout 300s
```

The matrix covers the default set, 24 labeled candidates with a long note, a
single candidate without the reference row, both palettes, all rotations and
asymmetric insets. It checks white safe-area margins, that every tile keeps its
exact configured RGB value in the capture, and physical dimensions, and rejects
an insufficient safe area. Set only `SWATCH_LAYOUT_DIR` to export HTML without
capture; that is not browser acceptance. See [VALIDATION.md](VALIDATION.md) for
actual evidence and the separate native architecture, cluster and
physical-display limits.

The independent module pins Go 1.27.3 and uses only the standard library.
Normal CI calls `check-swatch.yaml`; `swatch/vMAJOR.MINOR.PATCH` releases call
only Swatch checks and publish the exact tested native amd64/arm64 images to
`ghcr.io/dayflower/arprt-renderer-swatch` without rebuilding. The renderer is
registered with the common release coordinator. See the
[validation record](VALIDATION.md) for
verification evidence and limits.
