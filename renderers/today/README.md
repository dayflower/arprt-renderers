# ARPRT Today renderer

Display the current date in a configured time zone. Today draws the PNG directly and runs offline. ARPRT is an independent, unofficial Kubernetes controller for TRMNL
BYOS, with no affiliation with or endorsement by TRMNL.

![English date display reading November 7, Saturday, 2026](examples/sample-en.png)

## Quick start

Use an ARPRT installation with the `ArprtScreen` CRD. The published image
supports Linux amd64 and arm64. The Job renders offline without a capture service or external data source.

1. In [GitHub Releases](https://github.com/dayflower/arprt-renderers/releases),
   choose a tag starting with `today/v`. Its notes list the tag and immutable
   digest for `ghcr.io/dayflower/arprt-renderer-today`.
2. Download `screen.yaml` from the Release assets. For an older release without the
   asset, copy the matching example from that release's source tag under
   `renderers/today/` and set `spec.source.job.renderer.image` to the
   immutable reference in its release notes.
3. Set the time zone and date format in the ConfigMap. For the
   built-in English display in `Asia/Tokyo`, the config is optional.
4. Apply the edited YAML in the controller namespace and assign the resulting
   Screen to a Device in ARPRT. Substitute your controller namespace for `arprt`
   and the downloaded filename for `screen.yaml` when needed.

   ```sh
   kubectl apply -n arprt -f screen.yaml
   ```

## Configuration

Today changes the date on the first successful render after local midnight.
ARPRT controls the refresh interval. The example refreshes every 30 minutes.
The [configuration reference](CONFIGURATION.md) covers time zones, date formats,
fonts, colors, and cycling variants by display delivery.

## Development and validation

- [Development guide](DEVELOP.md)
- [Validation record](VALIDATION.md)
