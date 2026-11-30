package main

import (
	"bytes"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strings"
	"time"
	_ "time/tzdata"
	"unicode"
	"unicode/utf8"

	"github.com/lestrrat-go/strftime"
	"golang.org/x/text/language"
)

//go:embed assets/locales.json assets/*.ttf
var assets embed.FS

type localeData struct {
	DateFormat         string
	Months             strftime.MonthNames
	ShortMonths        strftime.MonthNames
	Weekdays           strftime.WeekdayNames
	ShortWeekdays      strftime.WeekdayNames
	DefaultMonths      *strftime.MonthNames
	DefaultShortMonths *strftime.MonthNames
}

func loadLocales() map[string]localeData {
	data, err := assets.ReadFile("assets/locales.json")
	if err != nil {
		panic(err)
	}
	var locales map[string]localeData
	if err := json.Unmarshal(data, &locales); err != nil {
		panic(err)
	}
	return locales
}

var locales = loadLocales()

func resolveLocale(tag string) (localeData, error) {
	// ValueError means the tag is well formed but has an unrecognized subtag.
	// The embedded CLDR data determines coverage independently of x/text.
	_, err := language.Raw.Parse(tag)
	var unknown language.ValueError
	if strings.Contains(tag, "_") || (err != nil && !errors.As(err, &unknown)) {
		return localeData{}, errors.New("locale must be a language tag")
	}
	key := strings.ToLower(tag)
	if locale, ok := locales[key]; ok {
		return locale, nil
	}
	base, _, _ := strings.Cut(key, "-")
	if locale, ok := locales[base]; ok {
		return locale, nil
	}
	return localeData{}, errors.New("locale has no bundled Gregorian calendar data")
}

type fontConfig struct {
	Weight int
	Style  string
}

func (f fontConfig) filename() string {
	switch f {
	case fontConfig{400, "normal"}:
		return "Regular.ttf"
	case fontConfig{400, "italic"}:
		return "Italic.ttf"
	case fontConfig{700, "normal"}:
		return "Bold.ttf"
	case fontConfig{700, "italic"}:
		return "BoldItalic.ttf"
	default:
		return ""
	}
}

type lineConfig struct {
	Format   string
	FontSize int
}

type config struct {
	zone      *time.Location
	font      fontConfig
	lines     []compiledLine
	colors    []colorPair
	selection colorSelection
	lineGap   int
}

type compiledLine struct {
	format *strftime.Strftime
	size   int
}

type textLine struct {
	text string
	size int
}

var errInvalidConfig = errors.New("invalid Today configuration")

// decodeObject walks one JSON object explicitly so duplicate keys and nulls
// cannot hide behind encoding/json's last-key-wins and zero-value behavior.
// The field callback rejects unknown names.
func decodeObject(data []byte, field func(name string, raw json.RawMessage) error) error {
	d := json.NewDecoder(bytes.NewReader(data))
	first, err := d.Token()
	if err != nil || first != json.Delim('{') {
		return errInvalidConfig
	}
	seen := map[string]bool{}
	for d.More() {
		key, err := d.Token()
		if err != nil {
			return errInvalidConfig
		}
		name, ok := key.(string)
		if !ok || seen[name] {
			return errInvalidConfig
		}
		seen[name] = true
		var raw json.RawMessage
		if d.Decode(&raw) != nil || bytes.Equal(bytes.TrimSpace(raw), []byte("null")) {
			return errInvalidConfig
		}
		if err := field(name, raw); err != nil {
			return err
		}
	}
	if end, err := d.Token(); err != nil || end != json.Delim('}') {
		return errInvalidConfig
	}
	if _, err := d.Token(); err != io.EOF {
		return errInvalidConfig
	}
	return nil
}

func parseConfig(data []byte) (config, error) {
	var cfg config
	var version int
	zone, tag := "Asia/Tokyo", "en"
	cfg.font = fontConfig{700, "normal"}
	cfg.selection = colorSelection{strategy: "cycle", interval: "day"}
	cfg.lineGap = defaultLineGap
	var lines []lineConfig
	if data != nil {
		if !utf8.Valid(data) {
			return cfg, errInvalidConfig
		}
		err := decodeObject(data, func(name string, raw json.RawMessage) error {
			switch name {
			case "version":
				return json.Unmarshal(raw, &version)
			case "timezone":
				return json.Unmarshal(raw, &zone)
			case "locale":
				return json.Unmarshal(raw, &tag)
			case "lineGap":
				if json.Unmarshal(raw, &cfg.lineGap) != nil || cfg.lineGap < 0 {
					return errors.New("lineGap must be a nonnegative integer")
				}
				return nil
			case "colors":
				var err error
				cfg.colors, err = parseColors(raw)
				return err
			case "colorSelection":
				return cfg.selection.parse(raw)
			case "font":
				return decodeObject(raw, func(name string, raw json.RawMessage) error {
					switch name {
					case "weight":
						return json.Unmarshal(raw, &cfg.font.Weight)
					case "style":
						return json.Unmarshal(raw, &cfg.font.Style)
					default:
						return fmt.Errorf("unknown font field %q", name)
					}
				})
			case "lines":
				var entries []json.RawMessage
				if err := json.Unmarshal(raw, &entries); err != nil {
					return err
				}
				if len(entries) < 1 || len(entries) > 3 {
					return errors.New("lines must contain 1 to 3 entries")
				}
				for index, entry := range entries {
					var line lineConfig
					err := decodeObject(entry, func(name string, raw json.RawMessage) error {
						switch name {
						case "format":
							return json.Unmarshal(raw, &line.Format)
						case "fontSize":
							return json.Unmarshal(raw, &line.FontSize)
						default:
							return fmt.Errorf("unknown line field %q", name)
						}
					})
					if err != nil {
						return fmt.Errorf("line %d: %w", index+1, err)
					}
					lines = append(lines, line)
				}
				return nil
			default:
				return fmt.Errorf("unknown configuration field %q", name)
			}
		})
		if err != nil {
			return cfg, err
		}
		if version != 1 {
			return cfg, errors.New("configuration version must be 1")
		}
	}
	if cfg.colors == nil {
		cfg.colors = []colorPair{defaultColors}
	}
	if zone == "" || zone == "Local" {
		return cfg, errors.New("timezone must be an IANA name or UTC")
	}
	var err error
	cfg.zone, err = time.LoadLocation(zone)
	if err != nil {
		return cfg, errors.New("unknown timezone")
	}
	if cfg.font.filename() == "" {
		return cfg, errors.New("font weight must be 400 or 700 and style must be normal or italic")
	}
	locale, err := resolveLocale(tag)
	if err != nil {
		return cfg, err
	}
	if lines == nil {
		lines = []lineConfig{{locale.DateFormat, 112}, {"%A", 64}}
		// The default CLDR pattern can call for stand-alone month names.
		// Explicit strftime formats always use the formatting forms.
		if locale.DefaultMonths != nil {
			locale.Months = *locale.DefaultMonths
			locale.ShortMonths = *locale.DefaultShortMonths
		}
	}
	names := strftime.NewLocale(
		strftime.WithMonths(locale.Months),
		strftime.WithShortMonths(locale.ShortMonths),
		strftime.WithWeekdays(locale.Weekdays),
		strftime.WithShortWeekdays(locale.ShortWeekdays),
	)
	for index, line := range lines {
		if line.FontSize <= 0 || !validFormat(line.Format) {
			return cfg, fmt.Errorf("line %d needs a valid single-line format and positive fontSize", index+1)
		}
		format, err := strftime.New(line.Format, strftime.WithLocale(names))
		if err != nil {
			return cfg, fmt.Errorf("cannot compile line %d format: %w", index+1, err)
		}
		cfg.lines = append(cfg.lines, compiledLine{format, line.FontSize})
	}
	return cfg, nil
}

func validFormat(format string) bool {
	if strings.TrimSpace(format) == "" || strings.IndexFunc(format, unicode.IsControl) >= 0 || strings.ContainsAny(format, "\u2028\u2029") {
		return false
	}
	for i := 0; i < len(format); i++ {
		if format[i] != '%' {
			continue
		}
		i++
		if i >= len(format) {
			return false
		}
		if format[i] == '-' {
			i++
			if i >= len(format) || (format[i] != 'm' && format[i] != 'd') {
				return false
			}
		} else if !strings.ContainsRune("AaBbmdYy%", rune(format[i])) {
			return false
		}
	}
	return true
}

func (cfg config) expand(now time.Time) ([]textLine, error) {
	date := now.In(cfg.zone)
	lines := make([]textLine, 0, len(cfg.lines))
	for i, line := range cfg.lines {
		text := line.format.FormatString(date)
		if strings.TrimSpace(text) == "" || strings.IndexFunc(text, unicode.IsControl) >= 0 {
			return nil, fmt.Errorf("line %d expanded to empty text or contains a control character", i+1)
		}
		lines = append(lines, textLine{text, line.size})
	}
	return lines, nil
}
