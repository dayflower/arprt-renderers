# Picsum development

## Local rendering and offline checks

Run from the repository root. Install Go (the toolchain is pinned in `go.mod`),
Python 3 and Make for development. uv is needed only for the shared Ruff checks;
Python is used for container/release tooling, not the renderer runtime:

```sh
make -C renderers/picsum setup
make -C renderers/picsum build
renderers/picsum/dist/renderer \
  --context renderers/picsum/fixtures/render-context-v1.json \
  --input /path/to/photo.jpg --output /path/to/picsum.png
renderers/picsum/dist/renderer \
  --context renderers/picsum/fixtures/render-context-spectra6.json \
  --palette rgb --input /path/to/photo.jpg --output /path/to/picsum-rgb.png
make -C renderers/picsum check
```

Use `--palette bw` for black/white output. JPEG, PNG, GIF (first frame), TIFF,
BMP and WebP inputs work with `--input`; omit it to fetch from Picsum. Other
Pillow-specific formats are not supported by the Go implementation. `--context`
defaults to `/arprt/context.json`, `--output` to `/arprt/output.png`. Output is
written to a unique sibling `.picsum-*.tmp` file and atomically replaced,
preserving existing output if rendering fails. The output parent must exist and
be writable.

To build and exercise the actual image without any Picsum requests:

```sh
make -C renderers/picsum image
make -C renderers/picsum container-check
```

The container checker generates a synthetic color image and runs unit tests plus
the CLI with the network disabled, a read-only root, UID/GID 1000, all capabilities
dropped, no privilege escalation and no ServiceAccount token. Only the output
parent is mounted writable; there is no `/tmp` tmpfs. It tests default and custom
context/output paths and every supported palette/rotation combination. Unit-test
temporary files are redirected into that same output directory. A separate Go
test binary is compiled by the Dockerfile's `test-export` target and mounted
read-only into the production image. This keeps the test suite out of the shipped
image while exercising its runtime filesystem and security restrictions.
Neither normal runtime nor offline tests need package installation inside a
running container.

## Safe-area checks

An offline regression compares complete PNG bytes with and without asymmetric
insets at all four rotations. This is software evidence, not new controller or
physical-display acceptance.

## CI and releases

The [Picsum verification workflow](../../.github/workflows/check-picsum.yaml)
runs scoped Ruff checks, checks Go formatting, runs `go vet` and Go tests, and
runs the Python release guard tests. Its native amd64 and arm64 jobs build and
check the production image. The release calls this workflow directly and
publishes the tested native images.

## Building and publishing an image

`image` and `container-check` accept `IMAGE` and default to
`arprt-renderer-picsum:dev`. The `image` target also accepts `VERSION` and
`REVISION` for OCI labels.

To build/push a custom image, use your own registry and update
`spec.source.job.renderer.image`:

```sh
make -C renderers/picsum image IMAGE=registry.example.com/arprt-renderer-picsum:test
make -C renderers/picsum container-check IMAGE=registry.example.com/arprt-renderer-picsum:test
docker push registry.example.com/arprt-renderer-picsum:test
```

Image decoding with EXIF orientation, Lanczos fitting and RGB rotation use
`github.com/nao1215/imaging`; module versions are pinned in `go.mod`/`go.sum`.

Builds compile a static Go binary with fixed dependencies in `go.mod`/`go.sum`;
the Go build image is pinned by digest. The runtime uses `scratch` and contains
the binary, HTTPS CA certificates and license notices, with no shell, Python,
package manager or runtime dependency installation. Third-party licenses are
recorded in [THIRD_PARTY_NOTICES.md](THIRD_PARTY_NOTICES.md) and shipped in the image.
Release builds add OCI version, source repository, MIT license and source revision
labels. The release records the image index digest and source revision.

See the [release guide](../../notes/RELEASE.md) and [validation record](VALIDATION.md).

## Job contract

ARPRT creates the Job. It runs as UID/GID 1000, with a read-only root filesystem,
all capabilities dropped, no privilege escalation and no ServiceAccount token.
Only the specified output parent is writable; no `/tmp` or additional writable
directory is provided. Context is a read-only file mount.

## Source provenance

Imported from `examples/renderers/job/picsum/` in ARPRT v0.2.2 at the
[protocol baseline](CONFIGURATION.md#compatibility-and-limits). The repository-wide
[MIT license](../../LICENSE) applies to this renderer and its fixtures. Both synthetic
Context JSON files in `fixtures/` are unchanged copies of the same filenames
under `testdata/render-context/` in
`dayflower/arprt` at that same commit. Tests use these local copies without
fetching upstream data.
