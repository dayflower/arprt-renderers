package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"image/color"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"time"
)

func saveFile(t *testing.T, path string, data []byte) {
	t.Helper()
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatal(err)
	}
}

func readTestFile(t *testing.T, path string) []byte {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func contextJSON(palette string, rotation int, insets string) []byte {
	return fmt.Appendf(nil, `{"version":"v1","device":{"name":"synthetic-display"},
 "renderTarget":{"width":800,"height":480,"palette":%q,"rotation":%d,"safeAreaInsets":%s}}`,
		palette, rotation, insets)
}

func TestContextValidation(t *testing.T) {
	for _, raw := range [][]byte{
		contextJSON("gray4", 45, "{}"),
		contextJSON("invalid", 0, "{}"),
		contextJSON("gray4", 0, "null"),
		contextJSON("gray4", 0, `{"top":null}`),
		contextJSON("gray4", 0, `{"right":-1}`),
		contextJSON("gray4", 90, `{"left":480}`),
		contextJSON("gray4", 0, `{"top":480}`),
		contextJSON("gray4", 0, `{"bottom":1.5}`),
	} {
		if _, err := parseContext(raw); err == nil {
			t.Errorf("accepted %s", raw)
		}
	}
}

func TestRunUsesOneClockAndPreservesOutput(t *testing.T) {
	dir := t.TempDir()
	input := filepath.Join(dir, "context.json")
	output := filepath.Join(dir, "output.png")
	config := filepath.Join(dir, "config.json")
	saveFile(t, input, contextJSON("gray4", 0, "{}"))
	saveFile(t, config, []byte(`{"version":1}`))
	args := []string{"--context", input, "--output", output, "--config", config}
	if err := run(context.Background(), []string{"--config="}, io.Discard, time.Now); err == nil {
		t.Fatal("accepted an empty configuration path")
	}
	calls := 0
	now := func() time.Time {
		calls++
		return time.Date(2026, 12, 22, 0, 0, 0, 0, time.UTC)
	}
	if err := run(context.Background(), args, io.Discard, now); err != nil {
		t.Fatal(err)
	}
	if calls != 1 {
		t.Fatalf("read clock %d times", calls)
	}
	previous := readTestFile(t, output)
	inkBounds(t, assertPNG(t, previous))
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if err := run(ctx, args, io.Discard, now); err == nil {
		t.Fatal("render succeeded after cancellation")
	}
	if err := writeOutputs(ctx, output, []byte("cancelled"), "", nil); err == nil {
		t.Fatal("output replacement succeeded after cancellation")
	}
	saveFile(t, config, []byte(`{"version":2}`))
	if err := run(context.Background(), args, io.Discard, now); err == nil {
		t.Fatal("render succeeded with invalid config")
	}
	if !bytes.Equal(previous, readTestFile(t, output)) {
		t.Fatal("output changed after failure or cancellation")
	}
	temps, err := filepath.Glob(filepath.Join(dir, ".today-*.tmp"))
	if err != nil || len(temps) != 0 {
		t.Fatalf("unexpected temporary files %v: %v", temps, err)
	}
}

func TestProductionCLI(t *testing.T) {
	binary := os.Getenv("TODAY_CLI")
	if binary == "" {
		t.Skip("set by the production image checker")
	}
	runCLI := func(wantSuccess bool, args ...string) {
		t.Helper()
		message, err := exec.Command(binary, args...).CombinedOutput()
		if (err == nil) != wantSuccess {
			t.Fatalf("%v: %v: %s", args, err, message)
		}
	}
	runCLI(true)
	inkBounds(t, assertPNG(t, readTestFile(t, "/arprt/output.png")))

	dir := t.TempDir()
	output := filepath.Join(dir, "output.png")
	config := filepath.Join(dir, "config.json")
	saveFile(t, config, readTestFile(t, "fixtures/config.json"))
	runCLI(true, "--context", "/input/context.json", "--output", output, "--config", config)
	for _, palette := range []string{"gray4", "spectra6"} {
		for _, rotation := range []int{0, 90, 180, 270} {
			input := filepath.Join(dir, "context.json")
			saveFile(t, input, contextJSON(palette, rotation, `{"left":23,"right":67,"top":31,"bottom":53}`))
			runCLI(true, "--context", input, "--output", output, "--config", config)
			inkBounds(t, assertPNG(t, readTestFile(t, output)))
		}
	}
	previous := readTestFile(t, output)
	input := filepath.Join(dir, "context.json")
	saveFile(t, input, contextJSON("gray4", 90, `{"left":430}`))
	runCLI(false, "--context", input, "--output", output, "--config", config)
	saveFile(t, config, []byte(`{"version":1,"timezone":"Local"}`))
	runCLI(false, "--context", "/input/context.json", "--output", output, "--config", config)
	if !bytes.Equal(previous, readTestFile(t, output)) {
		t.Fatal("CLI changed previous output after a failed render")
	}
	checkColorCycleCLI(t, runCLI)
}

func TestColorCycleCLI(t *testing.T) {
	checkColorCycleCLI(t, func(wantSuccess bool, args ...string) {
		t.Helper()
		if err := run(t.Context(), args, io.Discard, time.Now); (err == nil) != wantSuccess {
			t.Fatalf("%v: %v", args, err)
		}
	})
}

func checkColorCycleCLI(t *testing.T, runCLI func(bool, ...string)) {
	t.Helper()
	dir := t.TempDir()
	input := filepath.Join(dir, "context.json")
	output := filepath.Join(dir, "output.png")
	result := filepath.Join(dir, "result.json")
	config := filepath.Join(dir, "config.json")
	contextData := contextJSON("spectra6", 90, "{}")
	saveFile(t, input, contextData)
	saveFile(t, config, []byte(`{"version":1,"lineGap":24,
		"colors":[{"background":"#000000","foreground":"#fff338"},{}],
		"colorSelection":{"interval":"render"}}`))
	args := []string{"--context", input, "--output", output, "--config", config}
	for i, want := range []color.RGBA{{A: 255}, {255, 255, 255, 255}} {
		runCLI(true, args...)
		img := assertPNG(t, readTestFile(t, output))
		if got := color.RGBAModel.Convert(img.At(0, 0)); got != want {
			t.Errorf("image %d background: got %v, want %v", i, got, want)
		}
		if i == 0 {
			ink := false
			for y := 0; y < img.Bounds().Dy() && !ink; y++ {
				for x := 0; x < img.Bounds().Dx(); x++ {
					if color.RGBAModel.Convert(img.At(x, y)) == (color.RGBA{255, 243, 56, 255}) {
						ink = true
						break
					}
				}
			}
			if !ink {
				t.Fatal("image has no yellow foreground")
			}
		}
		var state struct {
			Version   string          `json:"version"`
			NextState json.RawMessage `json:"nextState"`
		}
		if err := json.Unmarshal(readTestFile(t, result), &state); err != nil || state.Version != "v1" || string(state.NextState) != fmt.Sprintf(`{"colorIndex":%d}`, 1-i) {
			t.Fatalf("unexpected result after image %d: version %q, state %s (%v)", i, state.Version, state.NextState, err)
		}
		saveFile(t, input, fmt.Appendf(nil, `{"rendererState":%s,%s`, state.NextState, contextData[1:]))
	}
	previous := readTestFile(t, output)
	runCLI(false, append(args, "--result", input)...)
	blockedResult := filepath.Join(dir, "result-directory")
	if err := os.Mkdir(blockedResult, 0o755); err != nil {
		t.Fatal(err)
	}
	runCLI(false, append(args, "--result", blockedResult)...)
	if !bytes.Equal(previous, readTestFile(t, output)) {
		t.Fatal("a result failure changed the previous PNG")
	}
}
