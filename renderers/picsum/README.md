# ARPRT Picsum renderer

Show a random photo from [Lorem Picsum](https://picsum.photos/) or render a mounted local image. ARPRT is an independent, unofficial Kubernetes controller for TRMNL
BYOS, with no affiliation with or endorsement by TRMNL.

## Quick start

Use an ARPRT installation with the `ArprtScreen` CRD. The published image
supports Linux amd64 and arm64. Allow DNS and outbound HTTPS to Lorem Picsum and its CDN for random photos.
A mounted local image needs no external service.

1. In [GitHub Releases](https://github.com/dayflower/arprt-renderers/releases),
   choose a tag starting with `picsum/v`. Its notes list the tag and immutable
   digest for `ghcr.io/dayflower/arprt-renderer-picsum`.
2. Download `screen.yaml` for gray4 or `screen-spectra6.yaml` for
   Spectra 6 from the Release assets. For an older release without the
   asset, copy the matching example from that release's source tag under
   `renderers/picsum/` and set `spec.source.job.renderer.image` to the
   immutable reference in its release notes.
3. Review the image fit and overlay settings for your display. For local photos,
   mount a read-only image and configure `--input` and its rendering mode.
4. Apply the edited YAML in the controller namespace and assign the resulting
   Screen to a Device in ARPRT. Substitute your controller namespace for `arprt`
   and the downloaded filename for `screen.yaml` when needed.

   ```sh
   kubectl apply -n arprt -f screen.yaml
   ```

## Configuration

In network mode, ARPRT supplies the display size and rotation. Use the gray4
example for monochrome displays and the Spectra 6 example for RGB output.
Both examples refresh every 10 minutes and use ARPRT's overlays. See the
[configuration reference](CONFIGURATION.md) for local-image modes, fitting, and Job paths.

## Development and validation

- [Development guide](DEVELOP.md)
- [Validation record](VALIDATION.md)
- [Changelog](CHANGELOG.md)
