# Changelog

## 0.2.1 (2026-12-03)

- Use Go Bold by default and allow a local static font to be embedded at
  build time. Render unsupported caption glyphs as `?`.

## 0.2.0 (2026-12-02)

- Render Swatch PNGs directly with a bundled font. The Job needs no capture
  service, credentials or network access.
- Support existing Screen arguments during migration and remove capture
  settings from both example Screens.
- Use the new rasterization for tile edges and text, which can change the
  resulting dither pattern across renderer versions.

## 0.1.0 (2026-11-24)

- Add a standalone Swatch Job renderer that displays solid color tiles labeled
  with `#rrggbb` for evaluating ARPRT palette conversion on physical displays.
- Add a built-in 24-color candidate set, configurable colors/labels/note and an
  optional palette reference row for gray4 and spectra6.
- Add fixed landscape/portrait grids, black/white overlay text chosen by WCAG
  contrast, safe areas, validated capture, clockwise rotation and atomic opaque
  RGB PNG output.
- Add offline source/container tests, opt-in browser checks and independent
  native amd64/arm64 verification and release workflows.
