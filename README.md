# ARPRT renderers

Renderers provided and maintained by the [ARPRT project](https://github.com/dayflower/arprt),
an independent, unofficial Kubernetes controller for TRMNL BYOS. Neither ARPRT
nor these renderers are affiliated with or endorsed by TRMNL.

## Renderers

| Renderer | Type | Purpose | External services |
| --- | --- | --- | --- |
| [RSS](renderers/rss/README.md) | Job | Display RSS feeds | [webcappi](https://github.com/dayflower/webcappi) for capture |
| [iCalendar](renderers/ical/README.md) | Job | Display month calendars and agendas | [webcappi](https://github.com/dayflower/webcappi) for capture |
| [Picsum](renderers/picsum/README.md) | Job | Display photographs | [Lorem Picsum](https://picsum.photos/), or none with local images |
| [Weather](renderers/weather/README.md) | Job | Display current weather and forecasts | [Open-Meteo](https://open-meteo.com/), [webcappi](https://github.com/dayflower/webcappi) for capture |
| [Prometheus](renderers/prometheus/README.md) | Job | Configurable metric dashboards | [Prometheus](https://prometheus.io/), [webcappi](https://github.com/dayflower/webcappi) for capture |
| [Countdown](renderers/countdown/README.md) | Job | Display days until a configured date | [webcappi](https://github.com/dayflower/webcappi) for capture |
| [Swatch](renderers/swatch/README.md) | Job | Display color tiles for palette conversion checks | None |
| [Today](renderers/today/README.md) | Job | Display the current date in a configured time zone | None |

Open a renderer's README for prerequisites, configuration and installation.
Choose a version from [GitHub Releases](https://github.com/dayflower/arprt-renderers/releases)
using the renderer's tag prefix. New releases provide digest-pinned Screen YAML
in their assets. For an older release, follow the tagged-example instructions
in the renderer's README.

## Development and releases

Each renderer owns its implementation, dependencies, image, version and release,
independently of ARPRT and the other renderers.

- [Development guide](notes/DEVELOP.md): local checks, CI and adding a renderer.
- [Release guide](notes/RELEASE.md): image publication and initial setup.
- [MIT license](LICENSE).
