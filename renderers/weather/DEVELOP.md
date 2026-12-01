# Weather development

## Local rendering

```sh
make -C renderers/weather setup
make -C renderers/weather build
make -C renderers/weather image
make -C renderers/weather container-check
renderers/weather/dist/renderer --latitude 35.0 --longitude 135.0 \
  --webcappi-url https://webcappi.example.com \
  --context /absolute/context.json --output /absolute/output.png
```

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

## Contracts and runtime

The imported baseline is ARPRT v0.2.2 Render Context v1. Context requires device.name
and an 800 × 480 gray4/spectra6 physical target; other sizes/palettes fail. Rotation
0/90/180/270 is clockwise and applied exactly once after capture. At 90/270 the
logical viewport is 480 × 800. ARPRT owns palette conversion, dithering, overlays
and device delivery size limits. The renderer's PNG ceiling is 32 MiB.

The webcappi contract follows the existing RSS renderer baseline: raw UTF-8 HTML
POST to `/capture`, `html_mode=file`, exact logical width/height and
`ready_selector=#weather-ready`, with no browser profile, resizing or full-page
capture. Readiness waits for installed fonts and two animation frames. URLs with
embedded credentials are rejected. Capture authentication is never sent to the
forecast API. Neither request follows redirects. Capture retries HTTP 503/504
once, with at most two seconds of backoff, within one shared 40-second budget.

The total execution deadline is 60 seconds, with a 15-second weather request
budget. Forecast JSON and Context are bounded to 2 MiB and 1 MiB respectively,
after decompression; HTML is bounded to 1 MiB. PNG signature, CRCs, static-image
structure, complete decoding and exact logical dimensions are validated before
rotation and opaque RGB encoding. Errors/cancellation preserve the previous output.
Temporary `.weather-*.tmp` files are unique siblings of the output, removed on
failure and renamed only after successful write/close and cancellation checks.

The scratch runtime contains a static Go binary, CA certificates, embedded
timezone data and licenses. It supports UID/GID 1000, read-only root, dropped
capabilities, no privilege escalation and no ServiceAccount token. Only the output
parent is writable; no writable `/tmp` or runtime installation is needed. Token
contents, coordinates, response bodies, Context device data and endpoint URLs are
not logged. Configure Job egress for Open-Meteo, DNS and the trusted capture service.

## Verification and releases

```sh
make check
make -C renderers/weather image
make -C renderers/weather container-check
```

Ordinary tests are offline and synthetic. Container checks export a separate
static test binary and run it with the exact production image, network none,
UID/GID 1000, read-only root and only the output parent writable. Loopback capture
stubs exercise the shipped CLI, default/custom paths, both palettes, all rotations,
PNG validation and previous-output preservation. No tests/fixtures ship in runtime.

Optional real-browser checks:

```sh
cd renderers/weather
WEATHER_WEBCAPPI=http://127.0.0.1:8080 WEATHER_LAYOUT_DIR=/tmp/weather-layouts \
go test -run '^TestBrowserLayouts$' -v -timeout 360s
```

This captures synthetic normal, missing-data, Fahrenheit and precipitation cases
for all layouts with both palettes in both orientations. It checks bounds, the
Now icon, the shared forecast-band heights and the drawn summary artwork. The
enlarged icons must be at least 1.5 times the long edge of the same artwork in
`full` at standard dimensions. Screenshots still need visual inspection. See
[VALIDATION.md](VALIDATION.md) for actual scope and limits.

Normal CI calls `check-weather.yaml` for scoped source checks and native Linux
amd64/arm64 image execution. Independent annotated `weather/vMAJOR.MINOR.PATCH`
releases matching VERSION on origin/main call only Weather verification. Release
publication transfers the exact tested images without rebuilding, refuses used
version/platform tags or existing releases, and publishes no `latest`. Publication
and deployment are separate actions; see the [release guide](../../notes/RELEASE.md).
