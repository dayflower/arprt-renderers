# Weather configuration

See the [README](README.md) for release assets and installation.

## CLI options

| Option | Default / behavior |
| --- | --- |
| `--latitude` | Required finite WGS84 latitude, -90 through 90 |
| `--longitude` | Required finite WGS84 longitude, -180 through 180 |
| `--location-name` | Optional display-only place name alongside current conditions (since 0.2.0) |
| `--model` | Omitted: Open-Meteo automatic selection; otherwise one model ID |
| `--temperature-unit` | `celsius`; accepts `celsius` or `fahrenheit` |
| `--layout` | `full`; accepts `full`, `daily`, `hourly` or `weekly` since Weather 0.6.1 |
| `--context` | `/arprt/context.json`, read-only Render Context v1 |
| `--output` | `/arprt/output.png`; parent must already exist |
| `--webcappi-url` | Required HTTP(S) base URL without credentials/query/fragment |
| `--webcappi-token-file` | Optional read-only Bearer token file, at most 8 KiB |
| `--input` | Optional read-only JSON snapshot instead of a live API request |

Zero coordinates are valid; omission, NaN and infinity are rejected. Model IDs
use lowercase ASCII letters, digits and underscores and are passed to `models`
without a local list that would become stale. The provider validates model
availability. Explicit models never fall back to a different model. A model may
cover fewer than seven days or omit variables; these values remain unavailable.
API request errors remain fatal. The API endpoint is fixed to the public
`https://api.open-meteo.com/v1/forecast`; commercial customer endpoints and API
keys are not supported. See [third-party notices](THIRD_PARTY_NOTICES.md).

`--input` supports offline reproduction with the same response schema, including
`timezone`, `utc_offset_seconds` and UNIX timestamps. Coordinates remain required
but are not checked against the snapshot's grid coordinates. Snapshot values must
already use the requested temperature unit and m/s; supplied unit metadata is
validated. Snapshots are not converted. The synthetic
[fixture](fixtures/forecast.json) is dated November 5, 2026; old data are not
relabeled as current forecasts. The renderer samples the execution clock once.

## Safe area

This renderer supports the optional `renderTarget.safeAreaInsets` extension from
[ARPRT v0.8.0](https://github.com/dayflower/arprt/blob/v0.8.0/notes/PROTOCOL.md#safe-area)
while retaining Render Context v1. Omitted objects/edges mean zero. Insets must
be integers from 0 through 4095 and leave positive logical width and height;
invalid values fail before acquisition/capture. Existing unknown Context fields
remain ignored.

Insets follow the upright logical viewing orientation, including 90/270-degree
targets; they are not rotated a second time. Capture still uses the full logical
viewport and the PNG remains physical 800 × 480. Existing design padding stays
inside the safe area, and omitted/zero insets preserve the previous layout.
Safe area does not reserve space for controller overlays.

Current conditions, hourly/daily forecasts and attribution use the inset
rectangle. The summaries size their artwork to the space left by the Now
header, forecast bands and attribution. Browser readiness rejects overflow
instead of publishing a clipped forecast.

## Layouts

| Layout | Content |
| --- | --- |
| `full` | Compact Today and Tomorrow summaries, eight three-hour slots and a seven-day forecast |
| `daily` | Enlarged Today and Tomorrow summaries |
| `hourly` | Enlarged summaries and eight three-hour slots |
| `weekly` | Enlarged summaries and a seven-day forecast that includes Today and Tomorrow |

All layouts start with the same compact Now header, including the current
weather icon when available. In `full`, the two summaries are side by side in
both orientations. In the other layouts, the
enlarged summaries are side by side in landscape and stacked in portrait.
The hourly and weekly forecast bands share the same content and height across
layouts. For an `ArprtScreen` using Weather 0.6.1,
append these entries to its existing `spec.source.job.renderer.args` list:

```yaml
- --layout
- hourly
```

## Display and time rules

- Today: date, English weather name/icon and API daily high/low and maximum precipitation probability.
- Now: temperature and a weather icon from the same Open-Meteo model sample
  (`current.temperature_2m` and `current.weather_code`). The header shows the
  sample's local time if either value is available. The temperature displays a
  dash when unavailable, and the weather icon is omitted when its code is
  missing. Samples over two hours from execution time or outside today's local
  date are treated as unavailable.
- Hourly Forecast: eight three-hour slots starting with the slot containing the
  execution time in the forecast location timezone, continuing into tomorrow.
  For example, 14:30 starts at 12:00, followed by 15:00, 18:00, 21:00 and
  tomorrow's 00:00 through 09:00. Each slot shows a weather icon, temperature, wind
  direction icon, wind speed and precipitation probability.
- Tomorrow: date, English weather name/icon and API daily high/low and maximum precipitation probability.
- 7-Day Forecast: today through six days later, including Today and Tomorrow; each day includes
  maximum precipitation probability.
- Footer: retrieval time, optional requested model and Open-Meteo
  attribution link. In snapshot mode the timestamp is processing time.

Dates are fixed month/day plus English weekday, such as `11/5 (Thu)`, without
zero padding. Time uses `03:00`. Date/weekday formatting is independent of future
translation. Labels and WMO code names are isolated in the English dictionary in `labels.go`;
English is the only shipped language, with no locale switch. Temperature unit is
independent of language: one decimal place, with negative zero normalized. The
current value, Today/Tomorrow high and low values, hourly temperatures and section
legends show °C or °F. The enlarged summaries share a unit when both the high
and low are available. Weekly temperatures remain bare numbers. Missing forecast
values remain `—` without a unit. In `full`, the Tomorrow heading shows the date
before `Tomorrow`, for example `11/10 (Tue) Tomorrow`.
Wind uses one decimal place in m/s. Humidity is neither requested nor displayed.

`--location-name "Example City"` adds a plain-text place name on the left side
of the Now header. Omission or whitespace leaves the location empty. The
renderer trims surrounding whitespace and accepts up to 128 Unicode characters
without control characters. Long names fit on one line with an ellipsis, with
the full text available in the HTML title. The name is
display-only and does not change coordinates, model or timezone, and is never
sent to Open-Meteo. The timezone identifier is no longer displayed, but all
times still use the forecast location timezone. This option and display change
are available since Weather 0.2.0.

The API resolves the location timezone with `timezone=auto`. Hourly and current
UNIX instants are converted using embedded IANA timezone data, including DST.
Daily date labels use the API's `utc_offset_seconds` convention; they are not
reaggregated from the eight displayed hours. Week days are built by calendar
addition. When a selected local hour is nonexistent at a DST transition it is
unavailable; when repeated the first occurrence wins.

Wind arrows point toward the direction the wind travels: a northerly wind points
down. The API's incoming bearing is rotated 180 degrees. A speed that rounds to
0.0 m/s displays a calm circle. Missing direction displays a dash while preserving
available speed. WMO codes map to embedded icons; unknown codes display
an unknown icon/name. Individual missing values display `—`. When shown, the
weekly band keeps seven daily slots and the hourly band keeps eight hourly slots.
A response with no data displayable in the selected layout fails.
Malformed arrays, times, values and inverted daily high/low pairs fail.

Since Weather 0.2.0, the Render Context palette is used automatically: `gray4`
keeps monochrome artwork and text; `spectra6` adds restrained accents.
Daily highs are red, lows and precipitation probabilities blue. Sun artwork
is red, rain blue, thunderstorms yellow, and snow/hail light blue. Partly
cloudy, cloud, fog and unknown icons, current/hourly temperatures, wind, section headings,
borders and background retain their black/white appearance. Icons use one
stroke color each; pinned Lucide source files are unchanged. ARPRT still owns
final device palette conversion and dithering.

Landscape displays each forecast band in a single row. Portrait displays hourly
slots in two rows and weekly days in aligned date, weather, probability and
high/low columns. Hourly slots emphasize larger
weather icons and temperatures, followed by probability and wind; humidity is omitted. No external fonts, images, styles or browser data requests are made.
Only HTML-escaped text crosses into the page; SVG markup comes from pinned, embedded Lucide assets; wind arrows remain
renderer-authored. The capture service needs an installed sans-serif font.

## Precipitation and icon mapping

Multiple locations, model comparison, precipitation amounts, warnings, historical views,
additional languages and wind speed unit selection are outside the initial scope.

Precipitation probability is displayed as integer percent. Today/Tomorrow use
the label `Precip`; hourly and weekly sections label the probability once in
their headings and display only percentages in individual slots. Current
conditions do not request or display it. Hourly values use
`precipitation_probability` for the selected hour, not a three-hour aggregation.
Daily values use the API's `precipitation_probability_max` for the full day, not
a maximum calculated from the displayed slots. Missing or unsupported values show
`—`, including when an explicitly selected model does not provide probabilities.
Values must be within 0–100%; supplied units must be `%`.

A live compatibility check on November 5, 2026 returned probabilities for automatic
model selection, while explicit `jma_seamless` returned null probabilities. Omit
`--model` to use automatic selection when probability availability matters. No
secondary model is fetched to fill an explicitly selected model's missing fields.

The Today and Tomorrow cards put the date, condition, temperature range and
precipitation probability beside the weather artwork. In `full`, the icon boxes
are capped at 96 px in landscape and 88 px in portrait. Before capture readiness,
the renderer centers each weather drawing inside its SVG using its actual
geometry bounds. This keeps sun, cloud and precipitation artwork visually aligned
in the weekly strip despite different internal whitespace. Wind arrows are not
repositioned by this step.

All 29 weather codes in Open-Meteo's published WMO interpretation table are
mapped, including 97 (heavy thunderstorm). Weather icons use a pinned subset of
[Lucide SVGs](icons/lucide/ORIGIN.md); original assets and licenses are vendored
under `icons/lucide/`. No external Go module or runtime icon download is required.

| Open-Meteo codes | Lucide artwork |
| --- | --- |
| 0 | `sun` |
| 1, 2 | `cloud-sun` |
| 3 | `cloud` |
| 45, 48 | `cloud-fog` |
| 51, 53, 55, 56, 57 | `cloud-drizzle` |
| 61, 66, 80 | `cloud-hail` |
| 63, 81 | `cloud-rain` |
| 65, 67, 82 | `cloud-rain-wind` |
| 71, 73, 75, 77, 85, 86 | `snowflake` |
| 95, 97 | `cloud-lightning` |
| 96, 99 | `regex` |
| Unknown or missing | `circle-question-mark` |

The artwork deliberately repurposes `cloud-hail` for light rain and `regex` for
hail, according to the dashboard's chosen visual mapping. Heavy rain uses
`cloud-rain-wind` without inferring wind speed from the weather code. English
condition names and accessible descriptions retain their weather-code meaning,
independent of the upstream icon names. Related conditions still share artwork,
including freezing precipitation and rain/snow showers.

## Location settings from a Kubernetes Secret

[screen-secret.yaml](screen-secret.yaml) contains a synthetic Secret and
ArprtScreen that pass latitude, longitude and the display name through
`renderer.env[].valueFrom.secretKeyRef`. ARPRT copies these standard environment
references and arguments into the renderer Job. Kubernetes expands
`$(WEATHER_LATITUDE)`, `$(WEATHER_LONGITUDE)` and `$(WEATHER_LOCATION_NAME)` in
the argument list before starting the process. No shell, Kubernetes client or
ServiceAccount token is needed in the renderer; it continues to accept ordinary
CLI arguments. See Kubernetes documentation on
[Secret environment variables](https://kubernetes.io/docs/tasks/inject-data-application/distribute-credentials-secure/#define-container-environment-variables-using-secret-data)
and [arguments using environment variables](https://kubernetes.io/docs/tasks/inject-data-application/define-command-argument-container/#use-environment-variables-to-define-arguments).

Use the `screen-secret.yaml` asset from the selected Release and replace the
synthetic capture URL.
Create the Secret and Screen in the same controller namespace; Secret references
cannot cross namespaces. Quote coordinate values under `stringData` as strings.
Keep actual personal values in your private deployment configuration.

All three Secret keys are required in this example. To omit the display name,
remove both its `WEATHER_LOCATION_NAME` environment entry and the
`--location-name` argument/value pair.

Newly created Jobs read the current Secret values. Changing a Secret does not
change an already started process's environment or trigger an immediate ARPRT
render. For an explicit configuration rollout, create a new versioned Secret
(for example `weather-location-v2`) and update all three Screen references.
Literal location values stay out of the Screen, but are expanded into the
running process's arguments; coordinates still go to Open-Meteo and the
display name is included in the HTML sent to webcappi. This example has been
checked offline, not applied to a cluster.

## Screen paths and refresh

ARPRT manages refresh, initially every 30 minutes in the example. For custom
`contextPath` or `imagePath`, pass matching `--context` or `--output` arguments.
