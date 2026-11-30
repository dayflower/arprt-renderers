# Today validation

## Local validation, 2026-11-29

- Fixed-clock cases cover the Tokyo midnight boundary, a leap day, the new
  year, UTC and a different local date in Los Angeles. Locale tests cover
  default and abbreviated English and Japanese, exact regional selection,
  fallback to a base language and rejection of unknown tags. All 766 bundled
  locale defaults compile and expand.
- Reviewed the landscape and upright portrait previews for one, two and three
  lines, all four Barlow Condensed faces, a long month name with inline year,
  and the Japanese default display. The chosen defaults are 112/64 px text,
  24 px padding, 12 px line gap and a 12 px shrink floor for inputs of at least
  12 px. Portrait checks use an asymmetric safe area and exercise shrinking.
- The standard production image passed the native Linux amd64 container check
  with networking disabled, a read-only root, UID/GID 1000, no capabilities
  and a writable output directory. The exported test binary exercised the
  shipped CLI through both palettes, all four clockwise rotations, default
  and custom paths, and preservation of the prior PNG after a failed render.
  Unit tests also check preservation after cancellation and verify that the
  output is an opaque 800 × 480 RGB PNG.
- A Linux amd64 custom image with Noto Sans CJK JP Bold in all four slots
  rendered the Japanese default in both orientations under the same Job
  restrictions. Using that single typeface in four slots verified embedding
  and rendering, with Barlow Condensed covering distinct styles and weights.

Reproduce the fixed-date layout previews after running `make setup` in this
directory. Set `TODAY_JAPANESE_FONT` to a static Japanese OpenType font to
include the Japanese images.

```sh
mkdir -p dist/previews
TODAY_PREVIEW_DIR="$PWD/dist/previews" \
TODAY_JAPANESE_FONT=/absolute/path/to/NotoSansCJKjp-Bold.otf \
go test -v -run 'TestLayoutOrientations|TestFitAndFailure|TestJapaneseCustomFont'
```

The Japanese check used [Noto Sans CJK JP Bold from Sans 2.004][noto],
SHA-256 `e53dcb0dcb2922e45d01aae1ebd2f382bb81d4229b18b6b883bd170678af1f76`.

The Go binary cross-compiled for Linux arm64. Native arm64 container
execution is assigned to the arm64 CI runner and has not been run locally. Kubernetes Job scheduling, output collection and
the first scheduled render after local midnight have not been tested in a
cluster. Physical readability on gray4 and Spectra 6 remains unverified.
The renderer was exercised against synthetic inputs for both palettes.

[noto]: https://github.com/notofonts/noto-cjk/blob/523d033d6cb47f4a80c58a35753646f5c3608a78/Sans/OTF/Japanese/NotoSansCJKjp-Bold.otf

## 2026-11-29 Today 0.1.0 publication

[Today 0.1.0](https://github.com/dayflower/arprt-renderers/releases/tag/today/v0.1.0)
was published from `fb6d6b6ea570ee65e2103674de9cfc4a0ea230fa`. The
[main CI run](https://github.com/dayflower/arprt-renderers/actions/runs/46215420113)
and [release workflow](https://github.com/dayflower/arprt-renderers/actions/runs/46215602697)
passed. The release workflow built and tested the production images natively
on Linux amd64 and arm64 under the Job security restrictions, then published
the tested images without rebuilding.

Anonymous pulls of `ghcr.io/dayflower/arprt-renderer-today:0.1.0` and the index
digest below passed for both platforms with a fresh Docker configuration.
The pulled images matched the expected platform and OCI source, version and
revision labels. The [Screen example](screen.yaml) pins the verified index.

```text
ghcr.io/dayflower/arprt-renderer-today@sha256:f0da1ebe05bfff0c2256caf820c91aba9f3003b8f4c3831bdd641ff002fbfd6d
```

After publication, the digest passed `container-check` on native Linux amd64.
Postpublication native arm64 execution, Kubernetes Job scheduling and output
collection, and physical display acceptance remain unverified.

## 2026-11-30 Today 0.2.0 publication

[Today 0.2.0](https://github.com/dayflower/arprt-renderers/releases/tag/today/v0.2.0)
was published from `10d1dfc7a76b71568e860115521e56a8a964a3eb`. The
[main CI run](https://github.com/dayflower/arprt-renderers/actions/runs/46345838978)
and [release workflow](https://github.com/dayflower/arprt-renderers/actions/runs/46346030328)
passed. The release workflow built and tested the production images natively
on Linux amd64 and arm64 under the Job security restrictions.

Anonymous pulls of `ghcr.io/dayflower/arprt-renderer-today:0.2.0` and the
index digest below passed on both platforms with a fresh Docker configuration.
Both images matched the expected platform and OCI source, version and revision
labels. The [Screen example](screen.yaml) pins the verified index.

```text
ghcr.io/dayflower/arprt-renderer-today@sha256:fa7625e623bdc42b14b777e5cceccfe8a06d0199a403847578b89c53e912245c
```

After publication, the digest passed `container-check` on native Linux amd64.
Postpublication native arm64 execution, Kubernetes Job scheduling and output
collection, and physical display acceptance remain unverified.

## Font manifest verification

The standard manifest reproduced all four Barlow Condensed files and the font
license byte for byte. The documented JSON example built locally and under
Docker with one Noto Sans CJK JP Bold input shared across all four slots. Both
images passed the Linux amd64 container check. The custom image rendered the
Japanese default in both orientations under Job restrictions and included
the Noto and CLDR license files.

## 2026-11-29 Today 0.1.1 publication

[Today 0.1.1](https://github.com/dayflower/arprt-renderers/releases/tag/today/v0.1.1)
was published from `511dd4775a2cdba3036ffd8dff559d05763ef9ca`. The
[main CI run](https://github.com/dayflower/arprt-renderers/actions/runs/46221940196)
and [release workflow](https://github.com/dayflower/arprt-renderers/actions/runs/46222071515)
passed. The release workflow built and tested the production images natively
on Linux amd64 and arm64 under the Job security restrictions.

Anonymous pulls of `ghcr.io/dayflower/arprt-renderer-today:0.1.1` and the
index digest below passed on both platforms with a fresh Docker configuration.
Both images matched the expected OCI source, version and revision labels.
The [Screen example](screen.yaml) pins the verified index.

```text
ghcr.io/dayflower/arprt-renderer-today@sha256:022dae32924ef2d45f43b6393d17f7738e28acc67c341dade9ab57101a38a1a6
```

After publication, the digest passed `container-check` on native Linux amd64.
Postpublication native arm64 execution, Kubernetes Job scheduling and output
collection, and physical display acceptance remain unverified.
