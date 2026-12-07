# ARPRT RSS renderer

Display headlines, summaries, thumbnails, and metadata from one RSS feed. ARPRT is an independent, unofficial Kubernetes controller for TRMNL
BYOS, with no affiliation with or endorsement by TRMNL.

![Maplewood Local News feed showing three sample headlines with summaries](examples/sample-en.png)

## Quick start

Use an ARPRT installation with the `ArprtScreen` CRD. The published image
supports Linux amd64 and arm64. The Job needs access to the feed and a webcappi capture service. If thumbnails
are enabled, the Job also needs access to their hosts.

1. In [GitHub Releases](https://github.com/dayflower/arprt-renderers/releases),
   choose a tag starting with `rss/v`. Its notes list the tag and immutable
   digest for `ghcr.io/dayflower/arprt-renderer-rss`.
2. Download `screen.yaml` from the Release assets. For an older release without the
   asset, copy the matching example from that release's source tag under
   `renderers/rss/` and set `spec.source.job.renderer.image` to the
   immutable reference in its release notes.
3. Set `--feed-url` and `--webcappi-url`. Review the profile,
   thumbnails, and pagination settings.
4. Apply the edited YAML in the controller namespace and assign the resulting
   Screen to a Device in ARPRT. Substitute your controller namespace for `arprt`
   and the downloaded filename for `screen.yaml` when needed.

   ```sh
   kubectl apply -n arprt -f screen.yaml
   ```

## Configuration

Use `--profile` to override automatic feed detection and `--images=false` to
avoid thumbnail requests. Optional [article pagination](CONFIGURATION.md#article-pagination)
uses ARPRT Job state. See the [configuration reference](CONFIGURATION.md)
for supported feeds, font requirements, options, and limits.

## Development and validation

- [Development guide](DEVELOP.md)
- [Validation record](VALIDATION.md)
