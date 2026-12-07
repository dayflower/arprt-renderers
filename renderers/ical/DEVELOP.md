# iCalendar development

## README sample

Use a [local webcappi](https://github.com/dayflower/webcappi#quick-start) at
`http://127.0.0.1:8080`. From this renderer directory, run the export below.
It serves the [fictional calendar](examples/community.ics) over loopback and
renders the month as of November 7, 2026 in Tokyo.

```sh
ARPRT_SAMPLE_WEBCAPPI=http://127.0.0.1:8080 \
ARPRT_SAMPLE_OUTPUT=examples/sample-en.png \
go test -run '^TestExportReadmeSample$' -count=1
```

## Local rendering

```sh
make -C renderers/ical setup
make check
make -C renderers/ical build
make -C renderers/ical image
make -C renderers/ical container-check
renderers/ical/dist/renderer --config /absolute/config.json \
  --context /absolute/context.json --output /absolute/output.png \
  --webcappi-url http://localhost:8080
```

## Job and capture contract

`--config` is required. Context/output default to `/arprt/context.json` and
`/arprt/output.png`. Context v1 must specify device.name and an 800×480 gray4 or
spectra6 target. Rotation defaults to zero; 90/270 use a 480×800 logical viewport
and rotate exactly once clockwise after capture. Output is an opaque RGB PNG;
ARPRT owns palette conversion, dithering and overlays. Use `dithering: none`
as the initial setting for text.

`--webcappi-url` is required and uses the service's default browser profile.
`--webcappi-token-file` optionally reads a separate Bearer token once before
source requests. It uses the same strict token grammar as source Bearer files.
Capture never follows redirects or forwards calendar credentials. POST uses
`html_mode=file`, the exact logical dimensions and `ready_selector=#ical-ready`.
Fonts must be installed on webcappi (Noto Sans CJK JP or Noto Sans JP recommended).
There are no external fonts, images or page requests. Readiness waits for local
fonts, measures available event slots and completes two animation frames.

`LoadInput` follows projected volume
symlinks and snapshots configuration, URLs and Basic/Bearer files before HTTP.
Sources fetch with bounded concurrency; all must succeed. A supervised private
worker resolves semantics with a shared five-second deadline, then produces
complete day models without subscription URLs, credentials or UIDs. A single
execution-start clock sample and 60-second deadline cover all stages.

The scratch runtime contains only a static renderer, CA certificates and
licenses, with embedded timezone data. No shell, browser, compiler, tests or
runtime installation is needed. Only the output parent is writable. A sibling
`.ical-*.tmp` file is closed, checked for cancellation and atomically renamed
only after complete PNG signature, CRC, static-image and dimension validation.
Capture/semantic/signal failures preserve prior output and clean temporary files.
Capture retries 503/504 once within a shared 40-second budget and the execution
deadline. Diagnostics use closed classes and never print input paths or HTTP
library errors. Calendar text is intentionally sent to the trusted capture
service; configure its access and logging accordingly.

## Safe-area checks

The opt-in `TestBrowserSafeArea` test captures synthetic content with asymmetric
insets (`top: 4`, `bottom: 8`, `left: 12`, `right: 16`) at all four rotations and
both palettes, checks white pixels outside the content rectangle, and verifies
physical output dimensions/rotation. Run it from this renderer's directory:

```sh
SAFE_AREA_WEBCAPPI=http://127.0.0.1:8080 \
SAFE_AREA_LAYOUT_DIR=/tmp/safe-area-layout \
go test -run '^TestBrowserSafeArea$' -v .
```

Ordinary source/container checks remain offline; the browser test requires a
separately operated webcappi and is skipped by default. Source/browser checks
are not Kubernetes or physical-display acceptance.

## Verification

`container-check` exports a separate static test executable, then mounts it
read-only into the exact production image with network none, UID/GID 1000,
read-only root, dropped capabilities, no privilege escalation and only the
output parent writable. Loopback stubs test real CLI execution, both palettes,
all rotations, default/custom paths, PNG failures and signal cancellation.
This validates software behavior; it does not establish Chromium layout.

For optional real-browser verification against a local webcappi:

```sh
cd renderers/ical
ICAL_WEBCAPPI=http://127.0.0.1:8080 ICAL_LAYOUT_DIR=/tmp/ical-layouts \
  go test -run '^TestLayouts$' -v -timeout 120s
```

The matrix captures empty, dense and long-text models with both views and
orientations. Review the resulting PNGs; successful stub captures alone do not
prove fonts or layout. Ordinary tests remain offline and synthetic.

The standalone `dist/ical-probe` still reads a private semantics request on
stdin and emits normalized instances. It performs no HTTP/capture/output work.
See [third-party notices](THIRD_PARTY_NOTICES.md) and
[validation scope](VALIDATION.md) for evidence and remaining limitations.

## CI and distribution

Normal CI calls [iCalendar checks](../../.github/workflows/check-ical.yaml), with
source checks and native Linux amd64/arm64 image builds and offline execution.
The source job also runs the isolated comparison module and release guard tests.
Native jobs assert architecture and OCI version/revision labels before testing.
A configured arm64 runner is not evidence of a successful arm64 execution;
consult [VALIDATION.md](VALIDATION.md) for completed runs and pending acceptance.

The [release workflow](../../.github/workflows/release-ical.yaml) accepts only
annotated stable `ical/vMAJOR.MINOR.PATCH` tags matching VERSION on origin/main.
It calls only iCalendar checks, then publishes the exact tested native image
archives without rebuilding. Publication uses independent
`ghcr.io/dayflower/arprt-renderer-ical` version/platform tags and no `latest`.
Existing version/platform tags or a GitHub release block publication; partial
publication requires a new version. The release record includes the immutable
index digest and exact source revision. Neither CI nor release automation tests
live subscriptions, a browser, a cluster or a physical display.

See the [release guide](../../notes/RELEASE.md) and [validation record](VALIDATION.md).
