package main

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"
	"time"
)

func TestDates(t *testing.T) {
	example := time.Date(2026, 12, 22, 12, 0, 0, 0, time.UTC)
	tests := []struct {
		name, config string
		now          time.Time
		want         []string
	}{
		{"defaults", "", example, []string{"December 22", "Tuesday"}},
		{"Japanese", `{"version":1,"locale":"ja"}`, example, []string{"12月22日", "火曜日"}},
		{"exact region", `{"version":1,"locale":"EN-gb"}`, example, []string{"22 December", "Tuesday"}},
		{"fallback", `{"version":1,"locale":"fr-US"}`, example, []string{"22 décembre", "mardi"}},
		{"Japanese short", `{"version":1,"locale":"ja-JP","lines":[{"format":"%b %a","fontSize":48}]}`, example, []string{"12月 火"}},
		{"English short", `{"version":1,"lines":[{"format":"%b %-d","fontSize":112},{"format":"%a","fontSize":64}]}`, example, []string{"Dec 22", "Tue"}},
		{"before midnight", `{"version":1,"lines":[{"format":"%Y/%m/%d %A","fontSize":112}]}`, time.Date(2024, 2, 28, 14, 59, 59, 0, time.UTC), []string{"2024/02/28 Wednesday"}},
		{"leap day", `{"version":1,"lines":[{"format":"%-m月%-d日","fontSize":112}]}`, time.Date(2024, 2, 28, 15, 0, 0, 0, time.UTC), []string{"2月29日"}},
		{"new year", `{"version":1,"lines":[{"format":"%B %-d, %Y","fontSize":112},{"format":"%A","fontSize":64},{"format":"%y %%","fontSize":40}]}`, time.Date(2026, 12, 31, 15, 0, 0, 0, time.UTC), []string{"January 1, 2027", "Friday", "27 %"}},
		{"still previous year in Los Angeles", `{"version":1,"timezone":"America/Los_Angeles","lines":[{"format":"%Y/%m/%d","fontSize":90}]}`, time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC), []string{"2026/12/31"}},
		{"UTC", `{"version":1,"timezone":"UTC","lines":[{"format":"%m/%d","fontSize":90}]}`, time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC), []string{"01/01"}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var raw []byte
			if test.config != "" {
				raw = []byte(test.config)
			}
			cfg, err := parseConfig(raw)
			if err != nil {
				t.Fatal(err)
			}
			lines, err := cfg.expand(test.now)
			if err != nil {
				t.Fatal(err)
			}
			var got []string
			for _, line := range lines {
				got = append(got, line.text)
			}
			if !reflect.DeepEqual(got, test.want) {
				t.Fatalf("got %q, want %q", got, test.want)
			}
		})
	}
}

func TestBundledLocaleDefaults(t *testing.T) {
	if len(locales) != 766 {
		t.Fatalf("got %d locales, want all 766 Gregorian locales from CLDR 48.0.0", len(locales))
	}
	for tag := range locales {
		raw, err := json.Marshal(map[string]any{"version": 1, "locale": tag})
		if err != nil {
			t.Fatal(err)
		}
		cfg, err := parseConfig(raw)
		if err != nil {
			t.Errorf("%s: %v", tag, err)
			continue
		}
		_, err = cfg.expand(time.Date(2026, 12, 22, 0, 0, 0, 0, time.UTC))
		if err != nil {
			t.Errorf("%s: %v", tag, err)
		}
	}
}

func TestInvalidConfig(t *testing.T) {
	for _, config := range []string{
		"", "null", "{}", `{"version":2}`, `{"version":1,"version":1}`,
		`{"version":1} {}`, `{"version":1,"extra":0}`, `{"version":1,"timezone":"Local"}`,
		`{"version":1,"timezone":"Earth/Ocean"}`, `{"version":1,"timezone":null}`, `{"version":1,"timezone":""}`,
		`{"version":1,"locale":"zz-ZZ"}`, `{"version":1,"locale":"en--GB"}`, `{"version":1,"locale":"en_GB"}`,
		`{"version":1,"font":{"weight":600}}`, `{"version":1,"font":{"style":"oblique"}}`,
		`{"version":1,"font":{"style":null}}`, `{"version":1,"font":{"weight":400,"weight":700}}`,
		`{"version":1,"lines":[]}`, `{"version":1,"lines":null}`, `{"version":1,"lines":[null]}`,
		`{"version":1,"lines":[{"format":"%A"}]}`, `{"version":1,"lines":[{"format":"%A","fontSize":-1}]}`,
		`{"version":1,"lines":[{"format":"%A","fontSize":1.5}]}`,
	} {
		if _, err := parseConfig([]byte(config)); err == nil {
			t.Errorf("accepted %q", config)
		}
	}
	for _, format := range []string{"", "   ", "%", "%-", "%x", "%-A", "%_d", "%3d", "%-é", "%A\n%B", "%A\r%B", "%A\u2028%B"} {
		raw, err := json.Marshal(map[string]any{"version": 1, "lines": []map[string]any{{"format": format, "fontSize": 12}}})
		if err != nil {
			t.Fatal(err)
		}
		if _, err := parseConfig(raw); err == nil {
			t.Errorf("accepted format %q", format)
		}
	}
	fourLines := `{"version":1,"lines":[` + strings.Repeat(`{"format":"%A","fontSize":12},`, 3) +
		`{"format":"%A","fontSize":12}]}`
	if _, err := parseConfig([]byte(fourLines)); err == nil {
		t.Fatal("accepted four lines")
	}
}
