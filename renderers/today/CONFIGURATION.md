# Today configuration

See the [README](README.md) for release assets and installation.

## Configuration

A configuration file must be a single UTF-8 JSON object, at most 64 KiB.
Unknown fields, duplicate fields and null values are rejected.

| Field | Values and defaults |
| --- | --- |
| `version` | Required integer `1` when using a configuration file |
| `timezone` | IANA time zone name or `UTC`, default `Asia/Tokyo` |
| `locale` | Language tag, default `en` |
| `font.weight` | `400` or `700`, default `700` |
| `font.style` | `normal` or `italic`, default `normal` |
| `colors` | Optional nonempty array of `{background, foreground}` color pairs, default white background and black text |
| `colorSelection.strategy` | `cycle` or `random`, default `cycle` |
| `colorSelection.interval` | `day` or `render`, default `day` |
| `lineGap` | Nonnegative integer in logical pixels, default `12` |
| `lines` | Optional array of one to three lines, in display order |
| `lines[].format` | Required single-line strftime format when specifying lines |
| `lines[].fontSize` | Required positive integer in logical pixels when specifying lines |

Time zone data is embedded. `Local` and unknown time zones are invalid.
The renderer reads the clock once when it starts.

```json
{
  "version": 1,
  "timezone": "Asia/Tokyo",
  "locale": "en",
  "font": {"weight": 700, "style": "normal"},
  "lines": [
    {"format": "%B %-d", "fontSize": 112},
    {"format": "%A", "fontSize": 64},
    {"format": "%Y", "fontSize": 40}
  ]
}
```

| Format | Meaning | Example |
| --- | --- | --- |
| `%A` / `%a` | Full / abbreviated weekday | `Tuesday` / `Tue` |
| `%B` / `%b` | Full / abbreviated month in date format context | `December` / `Dec` |
| `%m` / `%-m` | Padded / unpadded numeric month | `02` / `2` |
| `%d` / `%-d` | Padded / unpadded day of month | `03` / `3` |
| `%Y` / `%y` | Year / two-digit year | `2026` / `26` |
| `%%` | Literal percent sign | `%` |

Other specifiers, control characters, line breaks and blank formats are
rejected. Literal punctuation and spaces can be used, as in `%B %-d, %Y` or
`%Y/%m/%d`. To hide the year or weekday, omit its specifier or remove its line.

Without `lines`, Today uses the CLDR Gregorian month/day pattern at 112 px
and the full weekday at 64 px. For December 22, 2026, English displays
`December 22` and `Tuesday`. Japanese displays `12月22日` and `火曜日`,
with `火` for `%a`. With custom lines, the format controls the order and
separators, and the locale supplies the names. Numeric substitutions use ASCII
digits.

Today embeds the 766 Gregorian locales in CLDR 48.0.0. It matches language
tags case-insensitively, preferring an exact bundled tag and falling back to
its base language. For example, `en-GB` uses `22 December`, and `fr-US`
uses the `fr` data. A tag with no matching language is invalid. English
drawing was verified with Barlow Condensed. Japanese drawing was verified with
a replacement font. Languages that require shaping or right-to-left layout
need separate rendering verification.

### Colors and selection

Each color is an opaque `#RRGGBB` value. Hex digits are case-insensitive.
`background` fills the canvas and defaults to `#ffffff`. `foreground` applies to
every line and defaults to `#000000`. The two effective colors in a pair must
differ. A single pair stays fixed. For white text on black, use
`"colors": [{"background":"#000000","foreground":"#ffffff"}]`.

```json
{
  "version": 1,
  "timezone": "Asia/Tokyo",
  "colors": [
    {"background": "#ffffff", "foreground": "#000000"},
    {"background": "#000000", "foreground": "#ffffff"},
    {"background": "#000000", "foreground": "#fff338"}
  ],
  "colorSelection": {"strategy": "cycle", "interval": "day"},
  "lineGap": 24
}
```

| Strategy | Interval | Behavior |
| --- | --- | --- |
| `cycle` | `day` | Start at the first pair on 1970-01-01, advance one pair per local calendar day and wrap after the last pair. |
| `random` | `day` | Select a pair deterministically from the local date. Repeated renders on the same date with the same configuration use the same pair. |
| `random` | `render` | Draw a random pair on each renderer invocation, including retries. |
| `cycle` | `render` | Use ARPRT Renderer State to advance one pair per committed display delivery and wrap after the last pair. |

Daily selection uses the same local date as the displayed text. Random selection
can repeat a pair on consecutive dates or invocations. Tomorrow's index in a
daily cycle depends on the calendar date even if no Job ran today.

ARPRT handles device palette conversion. Use black and white for the same
pair on `gray4` and `spectra6`, or use the [Swatch reference colors](../swatch/SPEC.md#reference-row)
for a particular palette. The yellow above is a `spectra6` reference color.

### Cycling by display delivery

For `cycle` with `render` and multiple pairs, use Today 0.2.0 or later and an
ARPRT version with Renderer State support.
Enable state on the Screen's Job source:

```yaml
spec:
  source:
    job:
      state: {}
```

Today uses the first pair when Context omits `rendererState` or its saved
`colorIndex` is beyond the end of the array. It writes the next index in
`{"version":"v1","nextState":{"colorIndex":1}}` to `result.json` beside the
output PNG. For a custom Screen `state.resultPath`, pass the same path to
Today with `--result`. A result is written only for `cycle` with `render` and
multiple pairs. Without Screen state enabled, each Job starts at the first
pair. ARPRT commits the next index once when it issues the selected candidate's
display URL. Job completion, previews and PNG downloads leave the index intact.

## Fonts and layout

The standard image embeds static Barlow Condensed Regular, Italic, Bold and
Bold Italic. Bold is the default. For Japanese, build with fonts that contain
the required glyphs. Follow [the custom font build instructions](custom-fonts/README.md)
to select a build-time font manifest with static OpenType fonts and their licenses. Missing glyphs
use the font's normal drawing behavior. No system font installation is needed.
The image distributes the font and CLDR license notices.

Today uses 24 logical pixels of padding inside the safe area. `lineGap` sets
the distance between adjacent lines' ink bounds and applies equally to both gaps
in a three-line layout. Each line is centered horizontally and the group is
centered vertically. If the ink bounds or combined font sizes exceed the
available space, every line shrinks by the same factor while the gap stays
fixed. An input size of at least 12 px can shrink to 12 px. A smaller input size
is allowed and sets the floor for that line. Today reports an error if it
cannot fit the text at the minimum scale.
