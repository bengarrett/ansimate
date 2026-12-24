// Package main provides the ansimate command-line interface.
package main

import (
	"bytes"
	"errors"
	"flag"
	"fmt"
	"image/color"
	"io"
	"os"
	"path/filepath"
	"runtime/debug"
	"slices"
	"strings"
	"time"

	"github.com/bengarrett/ansimate"
)

const (
	bytesInKB = 1024
	bytesInMB = 1024 * 1024
	web       = "https://github.com/bengarrett/ansimate"
)

var (
	errNoInput        = errors.New("no input file specified")
	errOutput         = errors.New("output file already exists")
	errUnknownPalette = errors.New("unknown palette (valid: vga, amiga, mono, amber, green)")
	errFontConflict   = errors.New("cannot use -cga and -amiga together")
)

//nolint:gochecknoglobals
var (
	version string // populated by GoReleaser ldflags
	date    string // populated by GoReleaser ldflags
)

type flags struct {
	output   string
	palette  string
	baudRate int
	fps      int
	delay    time.Duration
	maximum  time.Duration
	lossy    bool
	cga      bool
	amiga    bool
	quiet    bool
	noOW     bool
	check    bool
	ver      bool
}

func main() {
	err := run(os.Stdout, os.Args[1:]...)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Oops, %v\n", err)
		os.Exit(1)
	}
}

func run(w io.Writer, args ...string) error {
	fs := flag.NewFlagSet("ansimate", flag.ContinueOnError)
	fs.SetOutput(w)
	fs.Usage = func() {
		printUsage(w)
	}

	var fl flags
	setupFlags(fs, &fl)

	err := fs.Parse(args)
	if err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return nil
		}

		return fmt.Errorf("parse flags: %w", err)
	}

	if fl.ver {
		fmt.Fprintf(w, "ansimate %s\n© 2026 Ben Garrett. All rights reserved. MIT license.\n%s\n",
			buildVersion(), web)

		return nil
	}

	arg := fs.Args()
	if len(arg) == 0 {
		printUsage(w)

		return errNoInput
	}
	if help(arg) {
		printUsage(w)

		return nil
	}
	if fl.quiet {
		w = io.Discard
	}

	input := arg[0]
	if fl.check {
		return executeCheck(w, input)
	}

	output := determine(input, fl.output, arg...)

	return execute(w, input, output, &fl)
}

// Help allows for the use of non standard flags to bring up the usage information.
// Which is less obnoxious than returning an error for first time users.
func help(args []string) bool {
	return slices.ContainsFunc(args, func(s string) bool {
		switch s {
		case "-h", "-help", "--help", "-?", "/?":
			return true
		default:
			return false
		}
	})
}

func buildVersion() string {
	v := resolveVersion()
	if d := resolveDate(); d != "" {
		return fmt.Sprintf("%s (%s)", v, d)
	}

	return v
}

func resolveVersion() string {
	if version != "" {
		return version
	}

	info, ok := debug.ReadBuildInfo()
	if !ok {
		return "devel"
	}
	if info.Main.Version != "" && info.Main.Version != "(devel)" {
		return info.Main.Version
	}
	for _, s := range info.Settings {
		if s.Key == "vcs.revision" && s.Value != "" {
			const shortSHA = 7
			if len(s.Value) > shortSHA {
				return s.Value[:shortSHA]
			}

			return s.Value
		}
	}

	return "devel"
}

func resolveDate() string {
	raw := date
	if raw == "" {
		raw = vcsTime()
	}
	if raw == "" {
		return ""
	}
	t, err := time.Parse(time.RFC3339, raw)
	if err == nil {
		return t.UTC().Format("2006-JAN-02")
	}

	return raw
}

func vcsTime() string {
	info, ok := debug.ReadBuildInfo()
	if !ok {
		return ""
	}
	for _, s := range info.Settings {
		if s.Key == "vcs.time" {
			return s.Value
		}
	}

	return ""
}

func setupFlags(fs *flag.FlagSet, fl *flags) {
	fs.StringVar(&fl.output, "o", "",
		"Destination WebP filename (defaults to <input>.webp)")
	fs.StringVar(&fl.output, "output", "",
		"Destination WebP filename (defaults to <input>.webp)")
	fs.StringVar(&fl.palette, "p", "vga",
		"Color palette: vga, amiga, mono, amber, green")
	fs.StringVar(&fl.palette, "palette", "vga",
		"Color palette: vga, amiga, mono, amber, green")
	fs.BoolVar(&fl.noOW, "n", false,
		"No overwriting existing outputs")
	fs.BoolVar(&fl.noOW, "no-overwrite", false,
		"No overwriting existing outputs")
	fs.IntVar(&fl.baudRate, "baud", ansimate.BaudRate,
		"Simulated BBS modem baud rate")
	fs.IntVar(&fl.fps, "fps", ansimate.FPS,
		"Target animation frame rate (FPS)")
	fs.DurationVar(&fl.delay, "delay", ansimate.EndDelay,
		"Duration to hold final frame before looping")
	fs.DurationVar(&fl.maximum, "max", 0,
		"Maximum animation duration cap (default unlimited)")
	fs.BoolVar(&fl.lossy, "lossy", false,
		"Enable lossy WebP compression (not recommended)")
	fs.BoolVar(&fl.cga, "cga", false,
		"Use 8x8 IBM CGA font instead of 8x16 VGA font")
	fs.BoolVar(&fl.amiga, "amiga", false,
		"Use Amiga Topaz 8x8 font (cannot be combined with -cga)")
	fs.BoolVar(&fl.check, "c", false,
		"Only detect if file is an ANSImation without converting")
	fs.BoolVar(&fl.check, "check", false,
		"Only detect if file is an ANSImation without converting")
	fs.BoolVar(&fl.quiet, "q", false,
		"Quiet output")
	fs.BoolVar(&fl.quiet, "quiet", false,
		"Quiet output")
	fs.BoolVar(&fl.ver, "v", false,
		"Display version")
	fs.BoolVar(&fl.ver, "version", false,
		"Display version")
}

func determine(input, flagOut string, arg ...string) string {
	if len(arg) > 1 && arg[1] != "" {
		return arg[1]
	}

	if flagOut != "" {
		return flagOut
	}

	ext := filepath.Ext(input)
	if ext != "" {
		return strings.TrimSuffix(input, ext) + ".webp"
	}

	return input + ".webp"
}

func executeCheck(w io.Writer, input string) error {
	f, err := os.Open(filepath.Clean(input))
	if err != nil {
		return fmt.Errorf("open: %w", err)
	}
	defer func() {
		_ = f.Close()
	}()

	ok, err := ansimate.Detect(f)
	if err != nil {
		if errors.Is(err, ansimate.ErrBinary) {
			fmt.Fprintf(w, "%s: Binary file (not ANSI art)\n", filepath.Base(input))

			return nil
		}

		return fmt.Errorf("detect: %w", err)
	}

	if ok {
		fmt.Fprintf(w, "%s: ANSImation detected\n", filepath.Base(input))

		return nil
	}

	_, _ = f.Seek(0, io.SeekStart)
	hasBlink, _ := ansimate.DetectBlink(f)
	if hasBlink {
		fmt.Fprintf(w, "%s: Static ANSI art (blinking text detected)\n", filepath.Base(input))

		return nil
	}

	fmt.Fprintf(w, "%s: Static ANSI art\n", filepath.Base(input))

	return nil
}

func execute(w io.Writer, input, output string, fl *flags) error {
	cfg, err := buildConfig(fl)
	if err != nil {
		return err
	}

	if fl.noOW {
		_, err := os.Open(filepath.Clean(output))
		if err == nil || !errors.Is(err, os.ErrNotExist) {
			return fmt.Errorf("no overwrite: %w", errOutput)
		}
	}

	f, err := os.Open(filepath.Clean(input))
	if err != nil {
		return fmt.Errorf("open input: %w", err)
	}
	defer func() {
		_ = f.Close()
	}()

	err = reportDetection(w, f, input)
	if err != nil {
		return err
	}

	fmt.Fprintf(w, "Converting %s -> %s (%d baud, %d fps)...\n",
		filepath.Base(input), filepath.Base(output), cfg.BaudRate, cfg.FPS)

	var buf bytes.Buffer
	start := time.Now()
	err = ansimate.Animate(&buf, f, cfg)
	if err != nil {
		return fmt.Errorf("animate: %w", err)
	}
	elapsed := time.Since(start)

	const filePerm = 0o600
	err = os.WriteFile(filepath.Clean(output), buf.Bytes(), filePerm)
	if err != nil {
		return fmt.Errorf("write output: %w", err)
	}

	reportFinished(w, output, elapsed)

	return nil
}

func reportDetection(w io.Writer, f *os.File, input string) error {
	ok, err := ansimate.Detect(f)
	if err != nil {
		return fmt.Errorf("detect: %w", err)
	}

	if ok {
		fmt.Fprintf(w, "Found an ANSImation in %s\n", filepath.Base(input))
		_, _ = f.Seek(0, io.SeekStart)

		return nil
	}

	_, _ = f.Seek(0, io.SeekStart)
	hasBlink, _ := ansimate.DetectBlink(f)
	_, _ = f.Seek(0, io.SeekStart)

	if hasBlink {
		fmt.Fprintf(w, "Found static ANSI art with blinking text in %s (generating blinking animation)\n",
			filepath.Base(input))

		return nil
	}

	fmt.Fprintf(w, "File: %s appears to be text or a static ANSI (converting anyway)\n", filepath.Base(input))

	return nil
}

func buildConfig(fl *flags) (*ansimate.Config, error) {
	if fl.cga && fl.amiga {
		return nil, errFontConflict
	}

	var pal [16]color.NRGBA
	switch strings.ToLower(fl.palette) {
	case "", "vga":
		pal = ansimate.PaletteVGA
	case "amiga":
		pal = ansimate.PaletteAmiga
	case "mono":
		pal = ansimate.PaletteMono
	case "amber":
		pal = ansimate.PaletteAmber
	case "green":
		pal = ansimate.PaletteGreen
	default:
		return nil, fmt.Errorf("%w: %q", errUnknownPalette, fl.palette)
	}

	return &ansimate.Config{
		BaudRate:    fl.baudRate,
		FPS:         fl.fps,
		MaxDuration: fl.maximum,
		EndDelay:    fl.delay,
		Lossy:       fl.lossy,
		CGA:         fl.cga,
		Amiga:       fl.amiga,
		Palette:     pal,
	}, nil
}

func reportFinished(w io.Writer, output string, elapsed time.Duration) {
	st, err := os.Stat(filepath.Clean(output))
	if err == nil {
		fmt.Fprintf(w, "Done! Saved %s (%s) in %v\n",
			output, humanSize(st.Size()), elapsed.Round(time.Millisecond))

		return
	}

	fmt.Fprintf(w, "Done in %v\n", elapsed.Round(time.Millisecond))
}

func humanSize(b int64) string {
	switch {
	case b >= bytesInMB:
		return fmt.Sprintf("%.1f MB", float64(b)/float64(bytesInMB))
	case b >= bytesInKB:
		return fmt.Sprintf("%.1f KB", float64(b)/float64(bytesInKB))
	default:
		return fmt.Sprintf("%d B", b)
	}
}

func printUsage(w io.Writer) {
	fmt.Fprintln(w, "ANSImate: Converts ANSI BBS animations into animated WebP images.")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "Usage:")
	fmt.Fprintln(w, "  ansimate [flags] <input.ans> [output.webp]")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "Flags:")
	fmt.Fprintln(w, "  -o, -output <file>   Destination WebP filename (default \"<input>.webp\")")
	fmt.Fprintln(w, "  -p, -palette <name>  Color palette: vga, amiga, mono, amber, green (default \"vga\")")
	fmt.Fprintln(w, "  -n, -no-overwrite    No overwriting existing outputs, instead abort")
	fmt.Fprintln(w, "  -q, -quiet           Silence output except for errors")
	fmt.Fprintln(w, "  -c, -check           Only detect if file is an ANSImation without converting")
	fmt.Fprintln(w, "  -v, -version         Display version")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "Output Tweaks:")
	fmt.Fprintln(w, "  -baud <int>          Simulated BBS modem baud rate (default 19200)")
	fmt.Fprintln(w, "  -fps <int>           Target animation frame rate (default 20)")
	fmt.Fprintln(w, "  -delay <duration>    Duration to hold final frame before looping (default 2s)")
	fmt.Fprintln(w, "  -max <duration>      Maximum animation duration cap (default none)")
	fmt.Fprintln(w, "  -lossy               Use lossy compression (usually not wanted)")
	fmt.Fprintln(w, "  -cga                 Use 8x8 IBM CGA font instead of 8x16 VGA font")
	fmt.Fprintln(w, "  -amiga               Use Amiga Topaz 8x8 font (cannot be combined with -cga)")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "Examples:")
	fmt.Fprintln(w, "  ansimate animation.ans")
	fmt.Fprintln(w, "  ansimate animation.ans output.webp")
	fmt.Fprintln(w, "  ansimate -check animation.ans")
	fmt.Fprintln(w, "  ansimate -baud 28800 animation.ans")
}
