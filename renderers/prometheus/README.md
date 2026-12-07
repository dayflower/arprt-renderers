# ARPRT Prometheus renderer

Display Prometheus metrics on an e-paper screen with [ARPRT](https://github.com/dayflower/arprt).
Dashboards can show current values, line histories, hourly or daily bars, and
text. ARPRT is an independent, unofficial Kubernetes controller for TRMNL BYOS.
ARPRT has no affiliation with or endorsement by TRMNL.

![Demo Website dashboard with request rate, p95 response time, and 24 hours of request traffic](examples/sample-en.png)

## Quick start

You need an ARPRT controller with its `ArprtScreen` CRD installed, a Prometheus
HTTP API reachable from the renderer Job, and a reachable webcappi service for
browser capture. The published image supports Linux amd64 and arm64.

1. Open [GitHub Releases](https://github.com/dayflower/arprt-renderers/releases)
   and choose a release whose tag starts with `prometheus/v`. Its notes list the
   tag and immutable digest for `ghcr.io/dayflower/arprt-renderer-prometheus`.
2. Download `screen.yaml` from that release's assets. It pins the image digest
   for the selected version. For an older release without this asset, open the
   source tree at the release tag, copy `renderers/prometheus/screen.yaml`, and
   set the renderer's `image:` to the immutable reference from the release notes.
3. Edit the file. In the ConfigMap, set `prometheus.url` and replace the example
   metric in `panels[0].query`. Set the webcappi URL in the renderer arguments
   and supply the credentials for each service separately. The example contains
   synthetic Secret values. For unauthenticated services, remove the corresponding
   auth configuration or token argument and its Secret, volume and mount.
4. Apply the file in the controller namespace and assign the resulting Screen to
   the intended device using ARPRT. Substitute your namespace for `arprt` if needed.

   ```sh
   kubectl apply -n arprt -f screen.yaml
   ```

The [tracked Screen template](screen.yaml) shows how the ConfigMap, Secrets,
and Screen fit together. Use the [Kubernetes configuration reference](CONFIGURATION.md#kubernetes-configuration-and-updates)
for updating immutable ConfigMaps, rotating credentials, and setting network access.

## Configuration

A dashboard can begin with one cell and one value panel. Use this as the
ConfigMap's `config.json` and add a `prometheus.auth` block if your API requires it.

```json
{
  "version": 1,
  "prometheus": {"url": "https://prometheus.example.com"},
  "layout": {"landscape": {"areas": ["power"]}},
  "panels": [
    {"id": "power", "type": "value", "query": "example_power_watts", "suffix": " W"}
  ]
}
```

- Set `timezone` for daily and hourly boundaries. The default is `Asia/Tokyo`.
- Add `line`, `bar`, `text` or `group` panels using the
  [panel and layout reference](CONFIGURATION.md#panels-and-placement).
  An omitted portrait layout places the panels in a single column.
- Use `staleAfter` with a bare instant vector selector to mark old values as
  stale. If every data panel is missing, the renderer preserves the
  previous output by default. Set `allMissing` to `display` to show the empty
  dashboard. See [freshness and missing data](CONFIGURATION.md#freshness-and-missing-data-contract).
- Targets use a physical 800 × 480 display with gray4 or spectra6 and clockwise
  rotation in 90-degree increments. Set `dithered: true` for the mixed
  spectra6 palette when dithering is enabled on the Screen. ARPRT v0.8.0
  introduced the optional [safe-area insets](CONFIGURATION.md#safe-area).

The [configuration reference](CONFIGURATION.md) covers all settings, query
variables, resource limits, snapshots, and display behavior. See the
[JSON Schema](config.schema.json) and the [summary](examples/summary.json),
[history](examples/history.json), [daily](examples/daily.json), and
[Demo Website](examples/website.json) dashboards for examples.

## Development and validation

- [Development guide](DEVELOP.md)
- [Validation record](VALIDATION.md)
- [Changelog](CHANGELOG.md)
