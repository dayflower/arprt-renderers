// Swatch renders solid color tiles for evaluating ARPRT palette conversion.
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
)

func run(parent context.Context, args []string, stdout, stderr io.Writer) error {
	ctx, cancel := context.WithTimeout(parent, 60*time.Second)
	defer cancel()
	flags := flag.NewFlagSet("swatch", flag.ContinueOnError)
	flags.SetOutput(stderr)
	configPath := flags.String("config", "", "Required swatch configuration JSON")
	contextPath := flags.String("context", "/arprt/context.json", "Render Context v1 JSON")
	output := flags.String("output", "/arprt/output.png", "Output PNG path")
	// Accept existing Screen arguments while operators migrate their manifests.
	flags.String("webcappi-url", "", "Deprecated and ignored")
	flags.String("webcappi-token-file", "", "Deprecated and ignored")
	if err := flags.Parse(args); err != nil {
		return err
	}
	if flags.NArg() != 0 || *configPath == "" {
		return errors.New("config is required; positional arguments are not accepted")
	}
	data, err := readFile(*configPath, configLimit)
	if err != nil {
		return errors.New("cannot read configuration")
	}
	cfg, err := parseConfig(data)
	if err != nil {
		return err
	}
	data, err = readFile(*contextPath, 1<<20)
	if err != nil {
		return errors.New("cannot read Context")
	}
	target, err := parseContext(data)
	if err != nil {
		return err
	}
	img, err := render(ctx, buildView(cfg, target), target)
	if err != nil {
		return err
	}
	data, err = outputPNG(img, target.rotation)
	if err != nil {
		return errors.New("cannot encode output")
	}
	if err := writeOutput(ctx, *output, data); err != nil {
		return errors.New("cannot replace output")
	}
	fmt.Fprintf(stdout, "Rendered swatch: 800x480 RGB, %d bytes\n", len(data))
	return nil
}

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	if err := run(ctx, os.Args[1:], os.Stdout, os.Stderr); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return
		}
		fmt.Fprintln(os.Stderr, "swatch:", err)
		os.Exit(1)
	}
}
