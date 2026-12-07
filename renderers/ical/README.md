# ARPRT iCalendar renderer

Display iCalendar subscriptions as a month grid or an upcoming agenda. ARPRT is an independent, unofficial Kubernetes controller for TRMNL
BYOS, with no affiliation with or endorsement by TRMNL.

![Community Calendar month view with timed and all-day events](examples/sample-en.png)

## Quick start

Use an ARPRT installation with the `ArprtScreen` CRD. The published image
supports Linux amd64 and arm64. The Job needs access to the configured HTTP(S) subscriptions and a webcappi
capture service with the fonts used by your calendars.

1. In [GitHub Releases](https://github.com/dayflower/arprt-renderers/releases),
   choose a tag starting with `ical/v`. Its notes list the tag and immutable
   digest for `ghcr.io/dayflower/arprt-renderer-ical`.
2. Download `screen.yaml` from the Release assets. For an older release without the
   asset, copy the matching example from that release's source tag under
   `renderers/ical/` and set `spec.source.job.renderer.image` to the
   immutable reference in its release notes.
3. Set your calendar sources, view, time zone, and webcappi URL.
   Replace the synthetic Secrets or remove unused credentials and mounts.
4. Apply the edited YAML in the controller namespace and assign the resulting
   Screen to a Device in ARPRT. Substitute your controller namespace for `arprt`
   and the downloaded filename for `screen.yaml` when needed.

   ```sh
   kubectl apply -n arprt -f screen.yaml
   ```

## Configuration

Set the display mode and calendar sources in the ConfigMap. Prefer
`imageProcessing.dithering: none` as a starting point for text. See
[input and configuration](INPUT.md), [display behavior](SEMANTICS.md#display-behavior),
and the [configuration schema](config.schema.json).

## Development and validation

- [Development guide](DEVELOP.md)
- [Validation record](VALIDATION.md)
- [Changelog](CHANGELOG.md)
