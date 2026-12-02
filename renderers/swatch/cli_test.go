package main

import (
	"bytes"
	"context"
	"fmt"
	"image/png"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

func mustRead(t *testing.T, path string) []byte {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func put(t *testing.T, path string, data []byte) {
	t.Helper()
	if err := os.WriteFile(path, data, 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestCLI(t *testing.T) { checkCLI(t, "") }

func TestProductionCLI(t *testing.T) {
	binary := os.Getenv("SWATCH_CLI")
	if binary == "" {
		t.Skip("set SWATCH_CLI to test the shipped executable")
	}
	if os.Getuid() != 1000 || os.Getgid() != 1000 {
		t.Fatal("wrong Job identity")
	}
	if err := os.WriteFile("/app/forbidden", []byte("x"), 0o600); err == nil {
		t.Fatal("writable runtime root")
	}
	for _, path := range []string{"/arprt/context.json", "/input/context.json"} {
		f, err := os.OpenFile(path, os.O_WRONLY, 0)
		if err == nil {
			f.Close()
			t.Fatal("writable Context")
		}
	}
	checkCLI(t, binary)
}

func checkCLI(t *testing.T, binary string) {
	t.Helper()
	root := t.TempDir()
	configPath, contextPath := filepath.Join(root, "config.json"), filepath.Join(root, "context.json")
	output := filepath.Join(root, "result.png")
	configuration := []byte(`{"version":1,"note":"Example <Harbor> & 湾","colors":[{"color":"#AAAA00","label":"候補"},{"color":"#808080"}]}`)
	put(t, configPath, configuration)
	// Projected volumes expose configuration through symlinks.
	link := filepath.Join(root, "projected.json")
	if err := os.Symlink(configPath, link); err != nil {
		t.Fatal(err)
	}
	invoke := func(args []string) error {
		if binary != "" {
			cmd := exec.Command(binary, args...)
			b, err := cmd.CombinedOutput()
			if err != nil {
				return fmt.Errorf("CLI: %s: %w", b, err)
			}
			return nil
		}
		return run(context.Background(), args, io.Discard, io.Discard)
	}
	assertPNG := func(path string) {
		t.Helper()
		data := mustRead(t, path)
		cfg, err := png.DecodeConfig(bytes.NewReader(data))
		if err != nil || cfg.Width != 800 || cfg.Height != 480 {
			t.Fatalf("output dimensions: %+v (%v)", cfg, err)
		}
		if data[24] != 8 || data[25] != 2 {
			t.Fatal("output is not 8-bit RGB PNG")
		}
	}
	base := []string{"--config", link}
	args := append(append([]string{}, base...), "--context", contextPath, "--output", output)
	for _, palette := range []string{"gray4", "spectra6"} {
		for _, rotation := range []int{0, 90, 180, 270} {
			put(t, contextPath, insetContextBytes(rotation, palette))
			if err := invoke(args); err != nil {
				t.Fatal(err)
			}
			assertPNG(output)
		}
	}
	prior := mustRead(t, output)
	legacy := append(append([]string{}, args...), "--webcappi-url", "ignored", "--webcappi-token-file", filepath.Join(root, "missing-token"))
	if err := invoke(legacy); err != nil || !bytes.Equal(prior, mustRead(t, output)) {
		t.Fatalf("legacy flags affected offline rendering: %v", err)
	}
	if binary != "" {
		if err := invoke(base); err != nil {
			t.Fatal(err)
		}
		assertPNG("/arprt/output.png")
		custom := append(append([]string{}, base...), "--context", "/input/context.json", "--output", output)
		if err := invoke(custom); err != nil {
			t.Fatal(err)
		}
		assertPNG(output)
	}

	prior = mustRead(t, output)
	for _, bad := range []string{`{}`, `{"version":1,"colors":[{"color":"#fff"}]}`, strings.Repeat("x", configLimit+1)} {
		put(t, configPath, []byte(bad))
		if err := invoke(args); err == nil || !bytes.Equal(prior, mustRead(t, output)) {
			t.Fatal("invalid configuration replaced output")
		}
	}
	put(t, configPath, configuration)
	for _, bad := range [][]byte{
		[]byte(`{}`),
		bytes.Repeat([]byte("x"), (1<<20)+1),
		safeContext(0, `{"left":400,"top":200}`),
	} {
		put(t, contextPath, bad)
		if err := invoke(args); err == nil || !bytes.Equal(prior, mustRead(t, output)) {
			t.Fatal("invalid Context or layout replaced output")
		}
	}
	put(t, contextPath, contextBytes(0, "gray4"))
	for _, bad := range [][]string{{}, {"--unknown"}, append(args, "unexpected")} {
		if err := invoke(bad); err == nil {
			t.Fatal("accepted invalid CLI arguments")
		}
	}
	if !bytes.Equal(prior, mustRead(t, output)) {
		t.Fatal("failure replaced prior output")
	}
	paths, err := filepath.Glob(filepath.Join(root, ".swatch-*.tmp"))
	if err != nil || len(paths) != 0 {
		t.Fatalf("temporary files leaked: %v (%v)", paths, err)
	}
}

func TestCLICancellation(t *testing.T) {
	root := t.TempDir()
	cfg := filepath.Join(root, "cfg")
	contextPath := filepath.Join(root, "context")
	output := filepath.Join(root, "output")
	put(t, cfg, []byte(`{"version":1}`))
	put(t, contextPath, contextBytes(0, "gray4"))
	put(t, output, []byte("prior output"))
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	args := []string{"--config", cfg, "--context", contextPath, "--output", output}
	if err := run(ctx, args, io.Discard, io.Discard); err == nil {
		t.Fatal("cancelled run succeeded")
	}
	if !bytes.Equal(mustRead(t, output), []byte("prior output")) {
		t.Fatal("cancelled run replaced prior output")
	}
}
