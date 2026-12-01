# Prometheus configuration

For prerequisites and installation, see the [renderer README](README.md).
For local rendering and test commands, see the [development guide](DEVELOP.md).

## Configuration

See [the synthetic example](fixtures/config.json) and
[config.schema.json](config.schema.json), JSON Schema draft 2020-12. `ParseConfig`
validates that embedded schema, applies its defaults once, then validates
cross-field constraints: globally unique IDs, rectangles, exact area membership,
timezone, bounded durations, variable scope, templates and ordered axis bounds.
Schema validation by an editor is necessary but does not perform these semantic
checks. Duplicate keys, nulls, trailing documents, invalid UTF-8 and JSON nesting
over 64 levels are rejected. No file or network access occurs during parsing.

Root keys are `version` (required, exactly 1), `timezone` (default `Asia/Tokyo`),
`prometheus`, `layout`, `panels` (all required), `allMissing` (`fail` by default,
or `display`), and `dithered` (boolean, default false). Set `dithered` to true only
when the Screen's `spec.imageProcessing.dithering` is not `none`; it selects the
[dithered spectra6 inks](#display-behavior) and has no effect on gray4. `Local` and unknown timezones fail. Unknown fields and fields
belonging to another panel type fail, even when supplied as false or zero.

`prometheus` accepts `url`, optional `auth`, and `scrapeInterval` (default `60s`).
The final URL is required: an explicitly supplied `--prometheus-url` overrides
`prometheus.url`, including when the configured URL is invalid. Explicitly empty
overrides fail. Only absolute HTTP(S) URLs without userinfo, query or fragment
are allowed; dot segments, repeated/escaped separators and control characters
in paths are rejected. `APIURL` preserves the base path
when appending `/api/v1/query` or `/api/v1/query_range`. All redirects are
rejected. URLs and queries must never appear in routine logs or errors.

`auth` requires `type` (`bearer` or `basic`) and an absolute `credentialsFile`
path, up to 512 characters. The credential file contract matches iCalendar:
Bearer is a token using `[A-Za-z0-9._~+/-]+={0,}` with optional surrounding
whitespace; Basic is a strict JSON object with nonempty UTF-8 `username` and
`password`, preserving whitespace and rejecting control characters and colons
in the username. Files are limited to 8 KiB and read once by `NewClient`, before
HTTP. That client is dedicated to Prometheus; capture integration must use its
own client and credentials. Credentials are not read by the planning library and
are never included in a snapshot.

All durations use positive whole `s`, `m` or `h` quantities, without combinations
or leading zeroes; maximum 366 days (8784h). Unicode string limits count code
points, not bytes. Titles/sign labels/reference labels are at most 64 characters,
prefixes/suffixes 32, text 512, legends 128 and input queries 8192. Numeric axis
bounds must be finite and between -1e100 and 1e100; when both are set, min < max.
`decimals` is 0–6, default 0. Prefix/suffix strings never trigger unit conversion.

## Panels and placement

Every panel has an `id` matching `^[a-z][a-z0-9-]{0,62}$` and a `type`.
IDs are globally unique, including group children. A child alone may specify
`grow` (integer 1–100, default 1). Optional titles belong to non-text panels.

| Type | Fields beyond ID/title |
| --- | --- |
| `value` | Required `query`; prefix/suffix/decimals; optional `size`, `signLabels` and `staleAfter` |
| `line` | Required `range`, `series` (1–8 queries); `minStep` (default `1s`); prefix/suffix/decimals, `yAxis`, `referenceLines`, `stack` |
| `bar` | Required `buckets`, `series` (1–4 queries); prefix/suffix/decimals, `yAxis`, `stack` |
| `text` | Required `text`; `format`, `size`, `weight`, `align`, `verticalAlign` |
| `group` | Required `panels` (1–12 non-group children); `direction`, `wrap`, `gap` |

`series` entries require `query` and accept `legend` and `style`. Styles are
`primary` (default), `secondary`, `tertiary`, `positive`, `negative`, `muted`.
Legend templates permit only `{{label_name}}` references, without whitespace or
expressions. The normalization contract uses complete label sets as identities
and sorts them lexicographically by label name/value, with configured query index
as a tie breaker. Missing legend labels become `?`; duplicate display names gain
stable numeric suffixes. Without a template, differing label pairs form the name;
otherwise the query index supplies a fallback. Returned series across all queries
and buckets of a panel are limited to 8; configured query count is a separate limit.

`referenceLines` permits at most 8 entries, each with **exactly one** of `value`
(a finite constant) or `query` (an instant query), plus optional `label` and
`style`. Reference queries use the value-variable scope and evaluate at `now`.
`stack` is boolean, default false, on line/bar only. Positive and negative stacks
have separate zero baselines; missing contributions remain unknown rather than
observed zero. A missing reference is omitted and does not count as panel data.

`signLabels` requires `positive` and `negative`, with optional `abs` (false by
default). Zero uses the positive label. Negative zero is normalized before
formatting. `buckets` requires `unit` (`day` or `hour`) and `count` (1–31).
`includeCurrent` defaults to true and selects the current partial bucket plus
the previous count−1; false selects count completed buckets.

Value panels, including group children, accept `size` as a fixed font size:

| `size` | Value | Text |
| --- | --- | --- |
| `small` | 40 px | 16 px |
| `medium` | 48 px | 20 px |
| `large` | 64 px | 28 px |
| `xlarge` | 80 px | 36 px |

All sizes are CSS pixels. Omitting `size` on a value panel preserves automatic
shrinking from 64 px down to 40 px to fit the available width. An explicit size
is fixed, including `large`: it never shrinks. It applies to the complete number
with its prefix and suffix, including the missing-value dash, but not the title
or status. Horizontal overflow uses ellipsis; insufficient height fails layout
readiness instead of clipping the fixed-size content.

For example, a fixed-size value panel:

```json
{
  "id": "power",
  "type": "value",
  "query": "sum(example_power_watts)",
  "suffix": " W",
  "size": "large"
}
```

`layout.landscape` is required; `layout.portrait` is optional. A Grid has required
`areas` (1–32 equal-length rows, 1–16 columns). Cells are top-level IDs or `.`.
Each top-level panel must appear, and each named region must form one rectangle.
`columns`/`rows` are whitespace-separated tracks of exactly the right count:
positive decimal `fr`, positive integer `px`, or `auto`; numeric amounts are at
most 800. No CSS functions or other CSS syntax are accepted. Omitted tracks are
all `1fr`. `gap` is an integer 0–32 CSS px, default 8.

Omitted portrait places panels in first-appearance order in landscape, scanning
left to right and then top to bottom, in one column; rows are `auto` except the
final `1fr`. It inherits landscape gap. A group defaults to `direction: row`,
`wrap: false`; `column` is also supported. Its omitted gap inherits the active
orientation's Grid gap. Wrapping uses a 120 px basis. Rendering prefixes CSS
area identifiers with `p-` so IDs such as `span` remain safe.

Text is always plain, HTML-escaped text. Only exact expressions of the form
`{{now "2006-01-02 15:04 MST"}}` are supported; the quoted Go time layout is 1–128
characters without quotes or newlines. No general template execution occurs.
Unknown, unbalanced or extra template delimiters fail. `format` is only `plain`;
`size` is `small`, `medium` (default), `large`, `xlarge`; `weight` defaults to
`normal` (or `bold`); horizontal alignment defaults to `start`, vertical to
`center` (both also accept `start`, `center`, `end`).

## Safe area

This renderer supports the optional `renderTarget.safeAreaInsets` extension from
[ARPRT v0.8.0](https://github.com/dayflower/arprt/blob/v0.8.0/notes/PROTOCOL.md#safe-area)
while retaining Render Context v1. Omitted objects/edges mean zero. Insets must
be integers from 0 through 4095 and leave positive logical width and height;
invalid values fail before acquisition/capture. Existing unknown Context fields
remain ignored.

Insets follow the upright logical viewing orientation, including 90/270-degree
targets; they are not rotated a second time. Capture still uses the full logical
viewport and the PNG remains physical 800 × 480. Existing design padding stays
inside the safe area, and omitted/zero insets preserve the previous layout.
Safe area does not reserve space for controller overlays. The dashboard grid
uses the inset rectangle. Fixed-pixel grids that cannot fit within the available
space fail layout readiness. The reduced plot width also affects query sampling.

## Clock and query variables

Times are nonnegative Unix seconds through year 9999. One localized `now` is
shared by every panel, timestamp and text expression. Day boundaries use local
calendar dates, including 23/25-hour DST days. Zones/dates with a nonexistent
midnight or skipped calendar date fail explicitly; repeated midnight uses its
earliest occurrence. Hour buckets are consecutive
elapsed hours anchored at the current local day's midnight; spring's missing
hour is skipped, fall's repeated hours remain separate and labels include the
numeric UTC offset. At half-hour DST transitions, hour labels may end in `:30`.
Completed buckets use their calendar end; current buckets use `min(end, now)`.
The plan preserves both that evaluation end and the uncut boundary and partial flag.

| Variable | Scope and replacement |
| --- | --- |
| `$__now` | All queries; fixed execution Unix second |
| `$__today_start` | All queries; local midnight Unix second |
| `$__today_range` | All queries; elapsed seconds from midnight, with `s` suffix |
| `$__range` | Line series only; configured period, as seconds with `s` suffix |
| `$__step` | Line series only; planned step, as seconds with `s` suffix |
| `$__rate_interval` | Line series only; max(4 × scrapeInterval, step + scrapeInterval) |
| `$__bucket_start` / `$__bucket_end` | Bar series only; actual start/clipped evaluation Unix seconds |
| `$__bucket_range` | Bar series only; actual elapsed evaluation duration with `s` suffix |

Tokens use ASCII letters, digits and underscores following `$`. Full tokens are
matched: `$__now_extra` cannot partially expand as `$__now`. Unknown, malformed
and out-of-scope variables fail. Other PromQL syntax is the operator's
responsibility and will be checked by Prometheus. Using a zero-length duration
variable at exact midnight (or an exact hour boundary) fails planning; the
renderer never changes a calendar boundary to make a selector legal. Use completed
buckets or queries based on timestamp subtraction when this case must succeed.

Value and freshness requests are instant evaluations at `now`. A line series
uses a range from `now - range` to `now`. Reference queries run at `now`.
Bar series run one instant query per configured query and bucket. Line ranges
use at most 500 evaluations per query. Use fixed or fractional columns and
non-wrapping groups for detailed line histories. Auto columns and wrapping
groups use a conservative sampling width and plan only two endpoint evaluations
unless `minStep` reduces that count. See [query planning](DEVELOP.md#query-planning)
for the step calculation.

## Freshness and missing data contract

`staleAfter` defaults to disabled. When enabled it is accepted only for a bare
named instant vector selector, optionally followed by a nonempty brace-enclosed
list of double-quoted label matchers. Aggregation, arithmetic, functions, range
selectors, `offset` and `@` are rejected for this option. The extra query is
`timestamp(<selector>)` at the same now. This restriction follows the
[Prometheus 2.42.0 engine's special treatment of timestamp on a selector](https://github.com/prometheus/prometheus/blob/v2.42.0/promql/engine.go#L1216):
aggregations/arithmetic receive evaluation timestamps and cannot establish the
age of the original data. Recording-rule sample age describes that rule's output,
not the age of its upstream inputs.

Normalization accepts 0 or 1 value sample and fails multiple samples before
nonfinite filtering. Empty results and NaN/±Inf are missing. Freshness response
errors or malformed/multiple/future timestamps fail; absent/nonfinite freshness
marks an otherwise present value stale, never fresh. Age strictly greater than
staleAfter marks it stale. Stale finite values still count as available data.
If every data panel is missing, `allMissing: fail` preserves the previous output;
`display` permits empty panels. Text-only screens are valid. Text and reference
lines never make an otherwise missing data screen available.

## Accepted Prometheus results

The parser follows the [Prometheus HTTP API float result formats](https://prometheus.io/docs/prometheus/latest/querying/api/):
instant queries accept scalar or vector; range queries require matrix. String
results, native histograms (including mixed float/histogram results), duplicate
label identities, invalid label/value types, duplicate/unsorted samples and
out-of-range/off-grid timestamps fail. Evaluation timestamps must be exact
nonnegative whole Unix seconds through year 9999 and match the planned instant
or range grid. Timestamp numeric tokens are limited to 32 bytes and exponents
to signed 8-bit integers before exact parsing. Float values must be decimal
strings, with optional exponent, or `NaN`, `Inf`, `+Inf`, `-Inf`; numeric overflow
fails. Optional warnings/infos must be string arrays; only counts survive
parsing. Unknown envelope/data metadata is ignored for API extensibility.
Individual result entries must contain exactly metric and float value(s).

## Display behavior

Text sizes are 16/20/28/36 CSS px; headings are 18 px. Value numbers automatically
shrink within 40–64 px when `size` is omitted or use a fixed 40/48/64/80 px when set.
Axis labels are 13 px and other chart labels 14 px. Display numbers group thousands
without unit conversion. Text lines, titles, numbers and bounded chart labels
use explicit ellipsis. Values never shrink below 40 px. Layouts that cannot fit
their panels, text lines or readable charts do not become ready and fail capture.
Each chart needs at least 160 px width and 180 px total height. Configuration
validity alone does not imply that an arbitrary Grid fits the viewport.

Charts use renderer-generated SVG with a nested normalized data plot and fixed
pixel labels, keeping the planned 96 px horizontal reserve. The browser only
places/truncates labels after measuring fonts; it never builds queries or alters
step. Y ticks use a 1/2/5 progression with 3–5 ticks for ordinary finite ranges;
constant and empty domains expand safely. Explicit axis bounds clip data. Bar
charts include zero unless explicitly bounded. Positive and negative stacks keep
separate bases, and unknown contributions stay absent. Missing buckets show a
dash; missing line steps split paths; isolated points get markers.

Direct series labels occupy the right margin, use stable numeric prefixes and
are shifted vertically to avoid collisions. Long names/axis units may be
ellipsized; use short legends and units for a small display. X ticks use local
hour/day boundaries and show the timezone/offset; colliding tick labels are
omitted without dropping data. Hour-bucket labels retain UTC offsets. A partial
bucket has an explicit `*` label and a `* partial` key, without a surrounding
outline. Its final physical-display treatment is still an operator acceptance item.

| Logical style | gray4 | spectra6 | spectra6, `dithered` |
| --- | --- | --- | --- |
| primary | Black, 3 px solid | Blue, 3 px | Blue, 3 px |
| secondary | Black, 3 px dashed | Red, 3 px | Red, 3 px |
| tertiary | Dark gray, 2 px with markers | Green, 3 px | Purple `#800080`, 4 px |
| positive / negative | Black fill / white fill with black outline | Green / red | Green / red |
| muted | Light gray | Black, 2 px dotted | Gold `#cc9900`, 4 px |

The native spectra6 yellow is too close to white on hardware and is never used.
Dithered mixtures (`#ff8000` orange, `#cc9900` gold, `#800080` purple, `#cc99ff`
lavender) need area, so their strokes are at least 4 px and their direct labels are
black. With `dithered`, a series other than positive/negative that repeats an
earlier series color takes the next unused hue from orange, lavender, purple,
gold, green, red and blue. Without dithering, these mixtures would collapse into
native inks, so they are not used. For the same reason, undithered spectra6
draws gridlines as sparse 1 px black dots and stale values in red instead of
light gray, which would convert to white.

Returned series additionally receive eight deterministic dash/marker combinations,
including when they share a logical style. Gray4 bars also vary opaque fills,
outlines and interior markers. Fills are opaque, with no gradients,
external fonts, assets or chart libraries. ARPRT owns final dithering/overlays.
Stale values retain their number in light gray (red on undithered spectra6) with
an explicit `! Stale` mark.

## Snapshots and limits

`ExpectedManifest(plan)` describes synthetic files using
[snapshot.schema.json](snapshot.schema.json). It never records live responses.
A snapshot directory contains `manifest.json` and files `response-000.json`,
`response-001.json`, etc. The manifest has `version: 1`, `planHash` and `entries`.
Each entry has the exact serialized `request` plus `file`. All request fields,
including unused numeric fields as zero, are required. PlanHash is lowercase
SHA-256 of Go's compact `encoding/json` serialization of the Plan. The plan
includes hashes of the defaulted configuration (including URL override) and
Context, fixed now, geometry, bucket metadata and ordered requests. Keep manifest
and plan together rather than attempting to reconstruct their hashes by hand.

`LoadSnapshot` requires exact plan hash, request order/parameters and file count;
files cannot be reused or escape the directory, including through symlinks.
Response files must be regular files. Extra unreferenced files are ignored.
It returns bounded raw response bytes. `ParseResponses` and `LoadModel` validate
them with the same `ParseResponse` parser used by the HTTP client.
Use `--now` to reproduce the same plan. There is no API fallback on missing
or mismatched snapshots. `--input` replaces only Prometheus access: rendering still requires webcappi.

| Resource | Limit |
| --- | --- |
| Configuration / Context | 256 KiB / 1 MiB |
| Panels | 24 top-level, 48 total including group containers |
| Grid | 32 rows × 16 columns (including generated portrait) |
| Group children / grow / gap | 12 / 1–100 / 0–32 px |
| Line query slots / bar query slots | 8 / 4 |
| Returned series per panel / line evaluations / bar buckets | 8 / 500 / 31 |
| Reference lines | 8 per line panel |
| Duration | 366 days, in positive integer s/m/h |
| Expanded query | 16 KiB |
| Snapshot manifest | 1 MiB |
| Response / cumulative response bytes | 4 MiB / 32 MiB, after decompression |
| Prometheus attempts | 256 including retries and auxiliary requests |
| Planned tasks | 128, reserving a retry for every task |
| Concurrency | 4, including auxiliary queries |
| Credentials file / generated HTML | 8 KiB / 1 MiB |
| Total / shared fetch budget / output reserve | 60 s / 20 s / 5 s |

See the [synthetic energy examples](DEVELOP.md#synthetic-energy-examples-and-browser-checks)
for commands to export and replay snapshots.

## Kubernetes configuration and updates

Create inputs in the controller namespace. The example mounts whole directories
read-only and uses mode 0444 so the Job's UID/GID 1000 can read projected files;
root-owned mode 0400 is unreadable to this user. Use namespace/RBAC isolation for
Secrets. Basic Prometheus authentication can instead mount a strict JSON file
with `username` and `password` and set `auth.type` to `basic`. Capture takes its
own bearer file via `--webcappi-token-file`; never reuse the Prometheus file.
Context and output paths are supplied by ARPRT. No writable configuration,
credential mount or extra temporary volume is needed.

Generate the configuration name from its content, for example:

```sh
kubectl create configmap prometheus-config --from-file=config.json --append-hash --dry-run=client -o yaml
```

Review/apply the new ConfigMap, then update the Screen's config volume reference
to that exact generated name. The tracked example uses a SHA-256 content suffix
instead; either method must change the reference when the content changes. Keep
the old ConfigMap until Jobs referencing it finish. Version Secrets similarly
and change their references for deterministic credential rollout. Existing Jobs
read credentials once at startup. Validate a configuration and queries before
rollout; a Secret/config update alone does not prove a successful render.

Where egress is restricted, allow the Job to reach cluster DNS (UDP/TCP 53),
Prometheus's actual HTTP(S) service port and webcappi's actual HTTP(S) service
port, using the site's namespace/pod selectors or destination CIDRs. The synthetic
HTTPS hosts use TCP 443. The renderer requires no other runtime download access;
Chromium runs in webcappi, whose own network policy is separate. NetworkPolicy
cannot generally select arbitrary DNS names. No cluster policy is installed by
these examples.
