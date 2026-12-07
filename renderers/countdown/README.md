# ARPRT Countdown renderer

Display the number of calendar days until a configured date. ARPRT is an independent, unofficial Kubernetes controller for TRMNL
BYOS, with no affiliation with or endorsement by TRMNL.

![Christmas countdown showing 18 days to go](examples/sample-en.png)

## Quick start

Use an ARPRT installation with the `ArprtScreen` CRD. The published image
supports Linux amd64 and arm64. The Job needs access to a webcappi capture service.

1. In [GitHub Releases](https://github.com/dayflower/arprt-renderers/releases),
   choose a tag starting with `countdown/v`. Its notes list the tag and immutable
   digest for `ghcr.io/dayflower/arprt-renderer-countdown`.
2. Download `screen.yaml` from the Release assets. For an older release without the
   asset, copy the matching example from that release's source tag under
   `renderers/countdown/` and set `spec.source.job.renderer.image` to the
   immutable reference in its release notes.
3. In the ConfigMap, set `targetDate` and the time zone. Replace
   the example webcappi URL in the renderer arguments.
4. Apply the edited YAML in the controller namespace and assign the resulting
   Screen to a Device in ARPRT. Substitute your controller namespace for `arprt`
   and the downloaded filename for `screen.yaml` when needed.

   ```sh
   kubectl apply -n arprt -f screen.yaml
   ```

## Configuration

```json
{
  "version": 1,
  "targetDate": "2027-01-01",
  "timezone": "Asia/Tokyo"
}
```

Use a `YYYY-MM-DD` date and an IANA time zone. The default time zone is
`Asia/Tokyo`. Add an optional `title` for the event name. See the
[specification](SPEC.md) and [configuration schema](config.schema.json).

## Development and validation

- [Development guide](DEVELOP.md)
- [Validation record](VALIDATION.md)
- [Changelog](CHANGELOG.md)
