# Countdown development

## README sample

Use a [local webcappi](https://github.com/dayflower/webcappi#quick-start) at
`http://127.0.0.1:8080`. From this renderer directory, render the example with
the clock fixed to December 7, 2026 in Tokyo:

```sh
ARPRT_SAMPLE_WEBCAPPI=http://127.0.0.1:8080 \
ARPRT_SAMPLE_OUTPUT=examples/sample-en.png \
go test -run '^TestExportReadmeSample$' -count=1
```

## Local rendering

```sh
make -C renderers/countdown setup
make -C renderers/countdown build
renderers/countdown/dist/renderer --config /absolute/config.json \
  --context /absolute/context.json --output /absolute/output.png \
  --webcappi-url http://localhost:8080
```

See the [specification](SPEC.md) for example configurations.

## Job and capture contract

`--config` and `--webcappi-url` are required. `--context` defaults to
`/arprt/context.json`, and `--output` to `/arprt/output.png`.
`--webcappi-token-file` optionally reads a bounded Bearer token file once.
Projected-volume symlinks are supported. Capture URLs must be absolute HTTP(S)
without userinfo, query or fragment. Redirects are rejected. Titles are sent to
the trusted capture service; input paths, titles and credentials are not logged.

Render Context v1 requires a nonempty `device.name` and physical 800 × 480
`gray4`/`spectra6` target. Clockwise rotation 0/90/180/270 defaults to zero;
90/270 capture a 480 × 800 logical viewport. Output remains physical 800 × 480,
8-bit opaque RGB. ARPRT owns final palette conversion, dithering and overlays;
start with `dithering: none` for text.

Optional `renderTarget.safeAreaInsets` uses upright logical coordinates, with
omitted edges zero and integer edges 0–4095 that leave positive dimensions.
Design padding remains inside the safe area; outside pixels remain white.
Insets do not reserve overlay space or rotate a second time. Unknown Context
fields are ignored; malformed known fields fail. Valid insets can still leave
too little room for the minimum layout, which then fails readiness.

Capture POSTs UTF-8 HTML to `/capture` with `html_mode=file`, exact logical
dimensions and `ready_selector=#countdown-ready`, using the default browser
profile. Readiness waits for installed fonts, measured fitting, bounds checks
and two animation frames. Capture shares a 40-second budget and retries 503/504
once within a total 60-second execution deadline. PNG size, CRCs, static-image
structure, decoding and dimensions are validated before rotation/encoding.

The scratch runtime contains a static binary, CA certificates and licenses,
with embedded timezone data. Only the output parent needs write access.
A unique `.countdown-*.tmp` sibling is closed and atomically renamed after success;
errors and cancellation preserve the previous output and clean temporary files.
No browser, shell, compiler, runtime installation or writable `/tmp` is needed.

## Build, validation and distribution

```sh
make check
make -C renderers/countdown image
make -C renderers/countdown container-check
```

The container checker mounts a separate exported static test binary into the
exact production image under network-none, UID/GID 1000, read-only root, dropped
capabilities and no privilege escalation. It exercises the shipped CLI, default
and custom paths, palettes, rotations, input/capture failures and SIGTERM.

Optional browser/layout checks require a separately operated local webcappi:

```sh
cd renderers/countdown
COUNTDOWN_WEBCAPPI=http://127.0.0.1:8080 COUNTDOWN_LAYOUT_DIR=/tmp/countdown-layouts \
  go test -run '^TestBrowserLayouts$' -v -timeout 180s
```

The matrix covers all status labels, absent/ordinary/long Unicode titles,
one/seven-digit numbers, both palettes, all rotations and asymmetric insets.
It checks nonempty output, white safe-area margins and physical dimensions,
and rejects an insufficient safe area. Set only `COUNTDOWN_LAYOUT_DIR` to export
HTML without capture; that is not browser acceptance. Ordinary tests remain
offline and synthetic. See [VALIDATION.md](VALIDATION.md) for actual evidence
and the separate browser, native architecture, cluster and physical-test limits.

The independent module pins Go 1.27.3 and uses only the standard library.
Normal CI calls `check-countdown.yaml`; `countdown/vMAJOR.MINOR.PATCH` releases
call only Countdown checks and publish the exact tested native amd64/arm64 images
without rebuilding. The renderer is registered with the common release
coordinator. See the
[validation record](VALIDATION.md) for
verification evidence and limits.
