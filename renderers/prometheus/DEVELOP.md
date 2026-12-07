# Prometheus development

The independent Go module pins Go 1.27.3 and uses the standard library, including
embedded IANA tzdata. For setup on a cluster, see the [renderer README](README.md).
For operator-facing settings and data semantics, see the [configuration reference](CONFIGURATION.md).
For recorded verification results, see the [validation record](VALIDATION.md).

## Compatibility and verification

The reviewed protocol baseline is
[ARPRT v0.2.2, revision d53e6f6b71bf1e3bb1c7495ae842aff08c4d1a87](https://github.com/dayflower/arprt/blob/d53e6f6b71bf1e3bb1c7495ae842aff08c4d1a87/notes/PROTOCOL.md).
`ParseContext` accepts Render Context v1 with device.name and physical 800×480
gray4/spectra6, and clockwise rotation 0/90/180/270 (omitted means 0).
Logical dimensions are 480×800 at 90/270 and 800×480 otherwise.
The capture contract follows
[webcappi revision d86aa33583120ddd90a3ab05b81d5fb5ff27dbde](https://github.com/dayflower/webcappi/blob/d86aa33583120ddd90a3ab05b81d5fb5ff27dbde/notes/API.md):
raw UTF-8 HTML POST to `/capture`, `html_mode=file`, exact logical viewport,
`ready_selector=#prometheus-ready`, no profile override, resizing or full-page
mode. The renderer waits for fonts and two frames, checks geometry before readiness,
validates the returned PNG, rotates once and atomically replaces output. ARPRT owns final
palette conversion, dithering and overlays. All runtime writes remain in the output parent; no writable `/tmp` is required.

```sh
make -C renderers/prometheus setup
make -C renderers/prometheus check
make check
```

Optional independent schema and browser geometry checks:

```sh
cd renderers/prometheus
PROMETHEUS_SCHEMA_PYTHON=python3 go test -run 'Test(ConfigDefaultsAndPortrait|ValueSizeConfig|RejectConfig|InputBoundaries)' -v
PROMETHEUS_BROWSER_IMAGE=your-local-chromium-image go test -run '^TestBrowserPlotWidths$' -v -timeout 240s
PROMETHEUS_BROWSER_IMAGE=your-local-chromium-image go test -run '^TestBrowserValueSizes$' -v -timeout 180s
```

The Python check requires an independently installed `jsonschema` with draft
2020-12 support; it is not a runtime or ordinary-test dependency. The browser
image must provide `/opt/chrome/chrome`; the experiment is network-disabled and
uses disposable browser-only `/tmp` and `/work` tmpfs, without exposing credentials.
It compares geometry of a minimal Grid/flex prototype, not finished renderer HTML
or image readability. `TestBrowserValueSizes` uses completed renderer HTML and a
DevTools pipe to check fixed sizes, automatic shrinking, ellipsis, missing/stale
values and height overflow in both orientations. Its browser image also needs
`/bin/sh`. See [VALIDATION.md](VALIDATION.md) for actual evidence.

## Local CLI and capture

`ParseOptions` accepts required `--config`, optional `--context` (default
`/arprt/context.json`), `--output` (default `/arprt/output.png`), `--input <dir>`,
`--prometheus-url`, and `--now <RFC3339>`, required `--webcappi-url`, and optional
`--webcappi-token-file` (a separate bounded Bearer credential file). An explicit now must use whole seconds.
Without it, the clock is sampled exactly once and truncated to seconds.
`BuildPlan` takes that instant explicitly and never reads a clock.

```sh
make -C renderers/prometheus build
renderers/prometheus/dist/renderer --config renderers/prometheus/examples/history.json \
  --context renderers/prometheus/fixtures/render-context-v1.json \
  --webcappi-url http://webcappi.example:8080 --output /absolute/output/dashboard.png
```

The output parent must already exist and be writable. Context, configuration,
snapshots and credentials need only read access. Capture and Prometheus use
independent HTTP transports and credentials; neither follows redirects. Capture
performs one attempt, with a deadline equal to the original execution deadline
minus the five-second output reserve. It cannot extend the 60-second total budget.
Failures report fixed classifications without lower-level URLs, PromQL or bodies.

## Query planning

`BuildPlan` takes the fixed execution instant explicitly and never reads a clock.

Value and freshness requests are instant evaluations at `now`; line uses
start=now−range, end=now; each queried reference is instant at `now`; bar uses one
instant request per configured query per bucket. Order is panel order, then
query order (bucket-major for bar). Request IDs are
`<panel>/<role>/<query-index>/<bucket-index>`; bucket index is −1 outside bar.
Roles are `value`, `freshness`, `range`, `reference`, `bucket`. They identify query
slots, not yet-normalized returned label sets. Constant references and text
produce no requests. Every auxiliary request counts against the same budget.

For fixed/fr columns, `PlotWidths` distributes the logical viewport minus gaps,
then applies group grow ratios, rounds down and reserves 96 px for axes/direct
labels. Browser CSS uses border-box, zero external padding, `min-width:0` on
Grid/flex children, and a plot with `min-width:1px`; additional decoration must fit
inside the reserved area. Auto columns and wrapping groups use a conservative
1 px sampling width because their content-dependent dimensions cannot be
predicted before data retrieval. This gives only the two endpoint evaluations;
use fixed/fr columns and non-wrapping groups for detailed histories. No browser
measurement or extra capture request is needed before API execution.

The number of intervals is max(1, min(499, plotWidth−1)). Step is the larger of
`minStep` and ceil(range/intervals), in whole seconds. Thus both endpoints fit
within 500 evaluations; Prometheus's final returned point can precede `end` if
step does not divide range. The normalization contract breaks a line whenever
adjacent finite samples are not exactly one planned step apart, or a nonfinite
sample occurs. It never bridges missing steps or interpolates gaps.

## Acquisition and panel models

`LoadConfig` reads and validates bounded configuration. `NewClient` freezes the
Prometheus URL and authorization, then `Client.Fetch` executes a validated Plan.
The client sends only form bodies, never queries in the URL, and includes an
integer-millisecond server timeout rounded down from the shared deadline.
Only a dial failure or a complete HTTP 503 response retries, once after a
cancellable one-second backoff. TLS, response-header/body failures, malformed
gzip/JSON, API errors and other HTTP statuses fail without retry. Identity and
gzip responses are supported; unknown content encodings fail. Every body read,
including partial reads and discarded retry bodies, charges the decompressed
budget. Concurrent reads reserve the remaining allowance; a single total-budget
probe byte detects overflow. A fatal failure cancels pending/active tasks and
returns no partial result map. No response is recorded automatically.

See [accepted Prometheus results](CONFIGURATION.md#accepted-prometheus-results)
for response formats and validation.

`LoadModel(ctx, config, plan, input)` selects live acquisition or the exact
snapshot, then calls `Normalize`. Snapshot mode never reads credentials and
never falls back to HTTP. A canceled context, bad snapshot, acquisition error or
normalization error returns no model. The runtime checks this boundary before capture or output writes; acquisition
and normalization alone never write output.
The caller owns the total execution deadline and later output reserve; the
client separately enforces the shared 20-second fetch ceiling. `FetchStats`
reports live attempts, decompressed bytes, annotation counts and elapsed time.
`Diagnostic` exposes only a validated panel ID and a fixed error classification;
underlying network/filesystem errors and server text are discarded. There is
no implicit logging.

Models contain leaf panels in configuration order; the configuration retains
group/layout information. A series identity is its full label set **and** query
index, so equal labels from different configured queries remain distinct. Sort
order compares sorted label name/value pairs, then query index. Default legends
include differing label pairs; an otherwise empty name becomes `Query N`.
Template misses become `?`; duplicate names receive ` (1)`, ` (2)`, etc., skipping
names already reserved by another series. No series is silently truncated,
including empty/nonfinite series or labels appearing only in another bucket.

Line models include the whole planned evaluation grid, with `Present: false`
at absent/nonfinite points; segments never bridge these gaps. Bar points retain
one slot per bucket and preserve the plan's partial/boundary metadata. Raw
missing points use a zero storage value with `Present: false`, never an observed
zero. Stack bases/tops use independent positive and negative accumulators in
stable series order. A missing earlier contribution marks every later present
contribution at that position `StackKnown: false`, conservatively for both signs;
such points are excluded from renderable segments. Their finite values still
count as available data. Nonfinite stack sums fail. References do not contribute
to stacks or availability. Value models preserve the signed numeric value,
formatted literal prefix/suffix, sign label and stale state. Displayed negative
zero is removed even when a small negative number rounds to zero.

Snapshot, configuration, response series counts, decompression, transport
concurrency/deadlines and credential limits are enforced. Generated HTML is limited to 1 MiB. The transport uses POST form
requests with a server `timeout` bounded by remaining shared fetch time. Timeout
is transport-dependent and is not part of snapshot identity. Only connection
failure and HTTP 503 retry once, with at most one second backoff within the same
budget. Retry bytes and attempts count cumulatively; cancellation never extends
a deadline. Capture receives at most the remaining total time minus the output
reserve. It cannot renew the total deadline.

## README sample

Use a [local webcappi](https://github.com/dayflower/webcappi#quick-start) at
`http://127.0.0.1:8080`. From this renderer directory, export the synthetic
snapshot and render the [Demo Website dashboard](examples/website.json):

```sh
make build
sample_dir=$(mktemp -d)
PROMETHEUS_EXAMPLE_OUTPUT="$sample_dir" go test -run '^TestExportSyntheticExamples$' -count=1
website="$sample_dir/website-gray4-0"
dist/renderer --config "$website/config.json" --context "$website/context.json" \
  --input "$website" --now 2026-11-07T12:00:00+09:00 \
  --webcappi-url http://127.0.0.1:8080 --output examples/sample-en.png
```

## Synthetic examples and browser checks

The tracked examples include [summary](examples/summary.json),
[history](examples/history.json) and [daily](examples/daily.json) energy
dashboards alongside the website dashboard. They use synthetic metric names
and public example hosts, without credentials.
Export deterministic Context/configuration/snapshot/HTML sets for both palettes
and orientations (fixed now `2026-11-07T12:00:00+09:00`):

```sh
cd renderers/prometheus
PROMETHEUS_EXAMPLE_OUTPUT=/absolute/disposable/examples go test -run '^TestExportSyntheticExamples$' -v
```

The exporter only creates synthetic responses; it cannot record live responses.
Histories contain a 30-minute gap, remaining energy and reference limits. Daily
buckets include missing data, negative export values and the partial current day.
To reproduce an exported set, pass its `config.json`, `context.json` and directory
as `--config`, `--context` and `--input`, plus the fixed `--now` above and a
webcappi URL. Snapshot mode still uses capture, and never falls back to the API.

Completed-HTML browser validation is opt-in and excluded from ordinary tests:

```sh
PROMETHEUS_WEBCAPPI=http://127.0.0.1:8080 \
PROMETHEUS_WEBCAPPI_TOKEN_FILE=/absolute/synthetic-token \
PROMETHEUS_LAYOUT_DIR=/absolute/disposable/screenshots \
go test -run '^TestBrowserDashboard$' -v -timeout 300s
```

Use a separately provisioned local webcappi with Chromium and CJK fonts; omit the
token-file variable when capture requires no authentication. This runs 17 cases
in both palettes and orientations, enforcing production readiness and comparing
planned/actual plot widths, and optionally saves PNG/HTML for visual inspection.
Browser geometry, screenshot inspection, stub contracts and production-container
verification are distinct evidence; see [VALIDATION.md](VALIDATION.md).

### Safe-area browser check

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

## Container and distribution

```sh
make check
make -C renderers/prometheus image
make -C renderers/prometheus container-check
```

The default image `arprt-renderer-prometheus:dev` is local only. `IMAGE`, `VERSION`
and `REVISION` override its name and OCI labels. The Dockerfile uses a pinned Go
builder and copies only the static CLI, CA certificates and licenses into scratch.
Timezone data, the two schemas, CSS and readiness JavaScript are embedded in the
binary. The Dockerfile-specific context allowlist excludes fixtures, examples,
snapshots, credential files and local outputs. Test sources enter only build/test
stages; neither tests nor a compiler enter the runtime. See
[third-party notices](THIRD_PARTY_NOTICES.md).

The checker builds the separate `test-export` stage, mounts that executable and
synthetic fixtures read-only, and invokes `/app/renderer` from the exact supplied
production image. Tests use only container loopback with network none, UID/GID
1000, read-only root, all capabilities dropped, no-new-privileges and `/arprt` as
the sole writable output parent (also TMPDIR). There is no writable `/tmp` or
runtime installation. It covers both palettes, four rotations, default/custom
paths, snapshot acquisition, independent credentials and failure preservation.
Only the host architecture executed locally is established by this command.

[Prometheus checks](../../.github/workflows/check-prometheus.yaml) run scoped
source checks and native Linux amd64/arm64 builds and execution. Normal CI calls
all renderer workflows and shared checks. The independent
[release workflow](../../.github/workflows/release-prometheus.yaml) calls only
Prometheus verification, exports the exact tested native image archives and
loads them for publication without rebuilding. It owns the `release-prometheus`
concurrency group, `prometheus/vMAJOR.MINOR.PATCH` annotated tags and
`ghcr.io/dayflower/arprt-renderer-prometheus` package, with no latest tag.
Guards reject VERSION/tag/checkout/main-ancestry mismatches and used release or
platform versions. The workflow attaches the digest-pinned `screen.yaml` to the
Release alongside `prometheus-index.json`. See the
[release procedure](../../notes/RELEASE.md) and [changelog](CHANGELOG.md).

## Operator acceptance handoff

Record each scope independently in [VALIDATION.md](VALIDATION.md):

- Compare instant values, freshness and range/bucket results with real Prometheus
  at the same fixed evaluation time and timezone. Check units, counter resets,
  aggregation and source timestamps; synthetic tests do not validate operator PromQL.
- Run the opt-in real-browser checks and inspect summary/history/daily PNGs for
  both palettes and orientations with the intended fonts, legends and units.
- In an isolated cluster, verify UID-readable ConfigMap/Secret mounts, Job
  security settings, DNS/egress, PVC output collection, Screen updates and hashed
  config/credential rollouts. Force API/capture failures and confirm the prior
  successful image survives without temporary-file leaks.
- On gray4 and spectra6 hardware, check text/axes, eight-series distinctions,
  stale/missing data, signed stacks and rotation/overlays. Decide whether the
  provisional `* partial` label is acceptable. Check spectra6 both with
  and without `dithered` (matching the Screen dithering), including 4 px mixed strokes.
- Before claiming arm64 support was executed, obtain passing native arm64 CI;
  a cross-build, pull or workflow definition alone does not establish execution.
