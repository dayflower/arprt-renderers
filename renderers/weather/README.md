# ARPRT Weather renderer

Display current conditions and daily, hourly, or weekly forecasts from Open-Meteo. ARPRT is an independent, unofficial Kubernetes controller for TRMNL
BYOS, with no affiliation with or endorsement by TRMNL.

![Weather screen for Tokyo with current conditions and hourly and seven-day forecasts](https://raw.githubusercontent.com/dayflower/arprt/main/notes/images/weather-renderer.png)

## Quick start

Use an ARPRT installation with the `ArprtScreen` CRD. The published image
supports Linux amd64 and arm64. The Job needs access to Open-Meteo and a webcappi capture service.

1. In [GitHub Releases](https://github.com/dayflower/arprt-renderers/releases),
   choose a tag starting with `weather/v`. Its notes list the tag and immutable
   digest for `ghcr.io/dayflower/arprt-renderer-weather`.
2. Download `screen.yaml` for inline coordinates or `screen-secret.yaml`
   to supply the location through a Kubernetes Secret from the Release assets. For an older release without the
   asset, copy the matching example from that release's source tag under
   `renderers/weather/` and set `spec.source.job.renderer.image` to the
   immutable reference in its release notes.
3. Set the latitude, longitude, and webcappi URL. Choose a layout
   and review the optional location name and temperature unit.
4. Apply the edited YAML in the controller namespace and assign the resulting
   Screen to a Device in ARPRT. Substitute your controller namespace for `arprt`
   and the downloaded filename for `screen.yaml` when needed.

   ```sh
   kubectl apply -n arprt -f screen.yaml
   ```

## Configuration

Choose `full` for a combined forecast, or `daily`, `hourly`, or `weekly`
for a single forecast view. Omit `--model` for Open-Meteo automatic selection.
See the [configuration reference](CONFIGURATION.md) for options, forecast
behavior, and [Secret-backed settings](CONFIGURATION.md#location-settings-from-a-kubernetes-secret).

## Development and validation

- [Development guide](DEVELOP.md)
- [Validation record](VALIDATION.md)
- [Changelog](CHANGELOG.md)
