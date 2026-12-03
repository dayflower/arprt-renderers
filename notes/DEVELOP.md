# Development

## Local checks

Use Make and uv for the shared checks, plus Python for container and release
tooling. Each renderer pins its own language toolchain and dependencies. Find
renderer-specific prerequisites, build commands and container checks through
the [renderer index](../README.md#renderers).

Run these commands from the repository root:

```sh
make setup
make check
```

`make setup` runs each renderer's `setup` target. `make check` runs shared Ruff
lint and format checks, the offline release-coordinator tests, and each
renderer's `check` target. Use `make format` to apply shared Python formatting.

To run the local checks for one renderer, set `renderer_dir` to its directory:

```sh
renderer_dir=renderers/NAME
make lint format-check RUFF_PATHS="$renderer_dir"
make -C "$renderer_dir" setup
make -C "$renderer_dir" check
```

The root Makefile pins Ruff, and the shared CI workflow pins uv.
`RUFF_PATHS` selects the checked or formatted paths and defaults to `.`.
Ruff uses the same Python target version and rules throughout the repository.

## CI and releases

The [CI workflow](../.github/workflows/ci.yaml) runs on pull requests, pushes to
main and manual dispatch. Its common job runs `make lint format-check tools-check`.
It calls each renderer's verification workflow separately so each workflow can
prepare its own toolchain and dependencies.

Each renderer release calls only that renderer's verification workflow. The
publish job uses the same native amd64 and arm64 images that passed the offline
container checks. The renderer's validation record documents the checks performed,
including the scope of any cluster or physical-display validation.

## Adding a renderer

Create `renderers/<name>/` with its own README, implementation/tests, fixed
dependencies, Makefile, Dockerfile, fixtures, VERSION and any release tooling.
Keep implementation and distribution boundaries aligned with this directory so
it can be extracted later.
Each renderer Makefile provides `setup` and `check`; the root discovers Makefiles
under `renderers/*/` and calls these targets for whole-repository work. Keep
renderer-specific build and container checks there as well.

Keep the root [README](../README.md) as a project introduction and renderer
index. Update it when adding or removing a renderer, or changing its type (Job or
HTTP), purpose or external service requirements. Keep each renderer README
focused on prerequisites, installation and common settings. Link to the full
configuration reference, the renderer's `DEVELOP.md` for local commands and
toolchain details, and its `VALIDATION.md` for verification results. Record
published versions and image digests in GitHub Releases.

ARPRT creates Jobs from an `ArprtScreen`, so Job renderers need no Helm chart.
If an HTTP renderer is added, install its Deployment/Service/configuration chart
separately from the controller Helm release and other renderers. Chart and image
versions may differ; do not bundle all renderers into the controller chart.
Consider splitting a renderer into its own repository when maintainers,
permissions, licensing or usage become independent.

The root LICENSE applies to all renderers and is copied into their images.
Use the repository root as the image build context with the renderer's Dockerfile
and a `Dockerfile.dockerignore` beside it to limit the context to its inputs and
LICENSE.

Add a renderer-specific verification workflow such as `check-<name>.yaml` with
its own toolchain setup, tests and native image checks. Call it from `ci.yaml`
for normal CI and directly from that renderer's release workflow. Do not call
all-repository setup/check targets from a renderer release. Give the renderer
its own `<name>/v*` tag filter, `ghcr.io/dayflower/arprt-renderer-<name>` image,
release guard and concurrency group. Changes to one renderer must not require
releasing another or changing the controller's version.
Keep synthetic Screen templates at `renderers/<name>/screen.yaml` and optional
`screen-*.yaml` variants beside it. Put `__ARPRT_RENDERER_IMAGE__` in each
template's renderer `image:` field. Use `tools/release_screens.py` to validate
templates before pushing images and to pin them to the published index digest
before creating the Release. The repository-wide `tools-check` exercises the
templates offline.
Run shared lint checks on every PR; do not add a common SDK or release framework
until multiple implementations need one. See [repository policy](../AGENTS.md) for
language, Git operations and commit attribution.

## Common release coordinator

`tools/release.py` is a repository-level operator tool for bump/check/publish/status,
not a renderer runtime or publication dependency. It uses Python 3.12+, Git and
GitHub CLI without extra Python dependencies. Renderer-specific guards, image
builds, release notes and distribution remain under each renderer.
See [RELEASE.md](RELEASE.md) for commands and manual postpublication work.

`make tools-check` runs offline tests with temporary Git repositories and fake
GitHub responses, including tag conflicts, exact-commit CI matching, pagination,
API errors, uncertain pushes, workflow delays, timeout/resume and release evidence.
It never pushes tags or creates a release. Normal CI runs these tests in the
common job; individual renderer release workflows do not depend on this tool.
