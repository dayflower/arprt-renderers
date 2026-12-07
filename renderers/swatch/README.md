# ARPRT Swatch renderer

Compare labeled color tiles on a physical display to evaluate ARPRT palette conversion and dithering. ARPRT is an independent, unofficial Kubernetes controller for TRMNL
BYOS, with no affiliation with or endorsement by TRMNL.

![Spectra 6 reference palette and candidate color tiles labeled with their hex values](examples/sample-en.png)

## Quick start

Use an ARPRT installation with the `ArprtScreen` CRD. The published image
supports Linux amd64 and arm64. The Job renders PNGs locally without runtime
network access.

1. In [GitHub Releases](https://github.com/dayflower/arprt-renderers/releases),
   choose a tag starting with `swatch/v`. Its notes list the tag and immutable
   digest for `ghcr.io/dayflower/arprt-renderer-swatch`.
2. Download `screen.yaml` for dithering disabled or `screen-dithered.yaml`
   for the Atkinson comparison from the Release assets. For an older release without the
   asset, copy the matching example from that release's source tag under
   `renderers/swatch/` and set `spec.source.job.renderer.image` to the
   immutable reference in its release notes.
3. To compare dithering modes, use the same color configuration in both assets
   and label each mode in `note`.
4. Apply the edited YAML in the controller namespace and assign the resulting
   Screen to a Device in ARPRT. Substitute your controller namespace for `arprt`
   and the downloaded filename for `screen.yaml` when needed.

   ```sh
   kubectl apply -n arprt -f screen.yaml
   ```

## Upgrading from browser capture

Use the Screen examples that match the image version. Swatch 0.1.0 requires a
webcappi URL. Direct-rendering builds still accept the old `--webcappi-url` and
`--webcappi-token-file` arguments and ignore their values. After switching the
image, remove these arguments and any volume mount used only for the token.
Use the same Swatch build across a comparison series because text rasterization
and grid rounding can change the final dither pattern.

## Configuration

Use `{"version": 1}` for the built-in 24-color set and palette reference row.
Set `colors` to test a custom set and `reference: false` to hide the palette row.
Optional `note` and `label` accept Unicode text. Swatch uses Go Bold by
default and draws `?` for a missing glyph. To display additional scripts such
as Japanese, [choose a font at build time](custom-fonts/README.md). See the
[specification](SPEC.md) and [configuration schema](config.schema.json).

## Development and validation

- [Development guide](DEVELOP.md)
- [Validation record](VALIDATION.md)
- [Changelog](CHANGELOG.md)
