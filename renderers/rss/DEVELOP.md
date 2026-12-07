# RSS development

## README sample

Use a [local webcappi](https://github.com/dayflower/webcappi#quick-start) at
`http://127.0.0.1:8080`. From this renderer directory, render the
[fictional feed](examples/community.xml):

```sh
make build
dist/renderer --context fixtures/render-context-v1.json \
  --input examples/community.xml --profile generic --images=false \
  --webcappi-url http://127.0.0.1:8080 --output examples/sample-en.png
```

## Local rendering

Install Go (toolchain pinned in `go.mod`), Make, Docker and Python 3 for container
checks. Python is not part of the runtime. Run from the repository root:

```sh
make -C renderers/rss setup
make -C renderers/rss check
make -C renderers/rss build
renderers/rss/dist/renderer \
  --context renderers/rss/fixtures/render-context-v1.json \
  --input renderers/rss/fixtures/rss2.xml \
  --webcappi-url https://webcappi.example.com \
  --output /path/to/output.png
```

See the [CLI options](CONFIGURATION.md#cli-options) for arguments.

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

The protocol baseline is [ARPRT v0.2.2 Render Context v1 and PNG contract](https://github.com/dayflower/arprt/blob/d53e6f6b71bf1e3bb1c7495ae842aff08c4d1a87/notes/PROTOCOL.md),
with [Job lifecycle and collection](https://github.com/dayflower/arprt/blob/d53e6f6b71bf1e3bb1c7495ae842aff08c4d1a87/notes/DESIGN.md#job-lifecycle-and-collection).
Context requires version, target and device.name; unknown fields are ignored.
Physical output is limited to 800 × 480 and gray4/spectra6 targets. gray16 and
other sizes are rejected. Clockwise rotations 0/90/180/270 are supported;
omission means 0. At 90/270, webcappi receives a logical 480 × 800 viewport;
otherwise 800 × 480. Rotation happens once in this renderer.

The [webcappi API baseline](https://github.com/dayflower/webcappi/blob/d86aa33583120ddd90a3ab05b81d5fb5ff27dbde/notes/API.md)
is version 0.1.7. The renderer uses raw UTF-8 `text/html` POST, `html_mode=file`,
viewport width/height and `ready_selector=#rss-ready`. It omits output resizing,
full-page capture and browser profile selection. Font and readiness checks occur
in webcappi. API source review establishes request compatibility, not an actual
Chromium capture or deployment compatibility test.

The overall deadline is 60 seconds, propagated into feed requests (15 seconds)
and all capture attempts combined (40 seconds). Capture HTTP 503/504 can retry
once. Retry-After integer seconds are capped at two; otherwise the delay is one
second. Capture 4xx and transport errors are not retried. Signal cancellation
aborts HTTP work and prevents output replacement. No retry uses an independent
deadline that can extend the overall budget.

Capture responses must be `image/png`, at most 32 MiB, with valid chunk CRCs,
no animation or trailing data, and exact logical dimensions checked before
pixel allocation. The complete image must decode. Transparency is composited
onto white and the image rotates into an opaque static 8-bit RGB PNG. ARPRT owns
palette conversion, dithering, overlays and the device delivery byte budget.
The renderer does not impose a 90,000-byte device budget on RGB source PNGs;
the controller's separate 32 MiB renderer input ceiling applies.

The runtime is a static Go binary in scratch, with CA certificates, embedded
timezones and licenses. No shell, Chromium, fonts, compiler or package manager
is installed. It supports UID/GID 1000, read-only root, all capabilities dropped,
no privilege escalation and no ServiceAccount token. The only writable mount
is the output parent. Temporary files are unique sibling `.rss-*.tmp` files;
write/close must succeed before rename. Errors and cancellation retain existing
output and remove temporary files. The controller decides prior-output fallback.
No independent writable `/tmp` is required.

When overriding ARPRT Job `contextPath` or `imagePath`, also pass matching CLI
`--context`/`--output`; the controller does not rewrite arguments. Use a dedicated
output parent, since its writable mount hides image contents at that path.

## Offline validation

```sh
make check
make -C renderers/rss image
make -C renderers/rss container-check
```

The checker builds a separate static test binary with the pinned Dockerfile
and mounts it read-only into the production image. Test fixtures are synthetic.
Local HTTP stubs provide RSS and synthetic asymmetric PNGs; tests never contact
external feeds or webcappi. Synthetic cases cover all five feed structures,
namespace prefix changes, metadata omissions, exact suffix/CTA boundaries and
mixed summaries. The real CLI also verifies each profile through capture-request
HTML inspection. With the container network disabled, stubs use only
container loopback. The checker launches the real `/app/renderer`, tests default
and separate custom Context/output paths, both target palettes and all four
rotations, including corner positions, opacity, capture failures and output
preservation. All test temporary files go into the output mount. The shipped
image contains no tests or fixtures. Release guard tests run through the renderer
Makefile on the host. `IMAGE` can select another locally built image for both `image` and `container-check`.

Image tests cover candidates, public-address policy, DNS pinning, private redirects,
size and decompression bounds, unsupported/corrupt images, extreme aspect ratios,
transparency, animation first frames, two-worker concurrency, mixed failures and
HTML budget fallback. An injected client permits local image HTTP stubs without
relaxing the default production policy. The production CLI also confirms that
private images are omitted by default, embedded with destination filtering disabled
(including a redirect), and never requested with `--images=false`. Text and PNG
output succeed in each case.

Automated captures use stub PNGs and do not test Chromium layout. Separately,
manual captures through a real webcappi browser on 2026-10-31 checked synthetic
Japanese headlines, paragraphs, bullets, categories and thumbnails at 800 × 480
and 480 × 800. All-image, mixed-image and no-image lists were visually inspected:
headlines and summaries were clamped, images retained their space and articles
outside the viewport were removed. These six screenshots establish layout for
those synthetic cases, not comprehensive font coverage or acceptance of live
feed content. A subsequent acceptance run captured the five live Google News,
NHK, Hatena Bookmark, Yahoo! News and Livedoor feeds through the real CLI at both
logical viewport sizes. All ten captures succeeded and were visually inspected; no layout
correction was needed. These are point-in-time visual checks. See the
[validation record](VALIDATION.md) for observed feed behavior, software and cluster
verification, public-image checks and the limits of physical-display observation.
See [third-party notices](THIRD_PARTY_NOTICES.md) for dependency licenses.

Run the opt-in pagination browser test from the renderer directory against a
local webcappi 0.2.0 instance. It compares two consecutive captures to reference
captures of the reported articles at both orientations with safe-area insets.

```sh
RSS_PAGINATION_WEBCAPPI=http://127.0.0.1:8080 \
go test -run '^TestBrowserPagination$' -v .
```

## CI and independent releases

[RSS checks](../../.github/workflows/check-rss.yaml) run renderer-scoped shared
Ruff checks, fixed-module setup, Go checks and offline release guard tests.
Separate native Linux amd64 and arm64 runners build the production image,
check OCI version/revision labels and execute the offline container checker.
[Normal CI](../../.github/workflows/ci.yaml) runs shared checks and checks for
all renderers. See the [validation record](VALIDATION.md) for completed checks.
[RSS releases](../../.github/workflows/release-rss.yaml) accept annotated,
canonical stable `rss/vMAJOR.MINOR.PATCH` tags matching VERSION on `origin/main`.
They call only RSS verification, transfer the exact tested native image archives
to publication, and refuse existing version/platform tags or GitHub releases.
No `latest` tag is published. The index metadata and release notes record the
immutable reference and source revision. See [release instructions](../../notes/RELEASE.md)
for setup, partial-publication recovery and public-availability verification.
