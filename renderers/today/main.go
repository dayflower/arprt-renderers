// Today renders the local date as an ARPRT Job.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/signal"
	"syscall"
	"time"

	"golang.org/x/image/font/opentype"
)

func run(ctx context.Context, args []string, stderr io.Writer, now func() time.Time) error {
	instant := now()
	flags := flag.NewFlagSet("today", flag.ContinueOnError)
	flags.SetOutput(stderr)
	var configPath string
	flags.Func("config", "Optional Today configuration JSON", func(path string) error {
		if path == "" {
			return errors.New("configuration path is empty")
		}
		configPath = path
		return nil
	})
	contextPath := flags.String("context", "/arprt/context.json", "Render Context v1 JSON")
	output := flags.String("output", "/arprt/output.png", "Output PNG path")
	resultPath := flags.String("result", "", "Renderer State result path (defaults to result.json beside the output PNG)")
	if err := flags.Parse(args); err != nil {
		return err
	}
	if flags.NArg() != 0 {
		return errors.New("positional arguments are not accepted")
	}

	var data []byte
	if configPath != "" {
		var err error
		data, err = readFile(configPath, 64<<10)
		if err != nil {
			return fmt.Errorf("cannot read configuration: %w", err)
		}
	}
	cfg, err := parseConfig(data)
	if err != nil {
		return err
	}
	data, err = readFile(*contextPath, 1<<20)
	if err != nil {
		return fmt.Errorf("cannot read Context: %w", err)
	}
	target, err := parseContext(data)
	if err != nil {
		return err
	}
	lines, err := cfg.expand(instant)
	if err != nil {
		return err
	}
	colors, result, err := cfg.selectColors(instant, target.RendererState)
	if err != nil {
		return err
	}
	if result != nil {
		*resultPath, err = resolveResultPath(*output, *resultPath, *contextPath, configPath)
		if err != nil {
			return err
		}
	}
	data, err = assets.ReadFile("assets/" + cfg.font.filename())
	if err != nil {
		return fmt.Errorf("cannot load embedded font: %w", err)
	}
	typeface, err := opentype.Parse(data)
	if err != nil {
		return fmt.Errorf("cannot parse embedded font: %w", err)
	}
	img, err := render(ctx, target, lines, typeface, colors, cfg.lineGap)
	if err != nil {
		return err
	}
	data, err = outputPNG(img, target.rotation)
	if err != nil {
		return fmt.Errorf("cannot encode PNG: %w", err)
	}
	return writeOutputs(ctx, *output, data, *resultPath, result)
}

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := run(ctx, os.Args[1:], os.Stderr, time.Now); err != nil && !errors.Is(err, flag.ErrHelp) {
		fmt.Fprintln(os.Stderr, "today:", err)
		os.Exit(1)
	}
}
