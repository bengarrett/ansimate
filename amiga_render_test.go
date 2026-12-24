package ansimate_test

import (
	"bytes"
	"testing"

	"github.com/bengarrett/ansimate"
)

func TestRenderAmigaFrame(t *testing.T) {
	t.Parallel()

	const (
		glyphW    = 8
		glyphH    = 8
		defaultFG = 7
		defaultBG = 0
	)
	cfg := &ansimate.Config{Amiga: true, Palette: ansimate.PaletteVGA}

	t.Run("pixel y offset", func(t *testing.T) {
		t.Parallel()

		// Reverse-video space at y=12 and y=13 should paint distinct rows 1px apart.
		src := []byte{0x9b, '7', 'm', 0x9b, '1', '2', 'y', ' ', 0x9b, '1', '3', 'y', '\r', ' '}
		img, err := ansimate.Frame(bytes.NewReader(src), cfg)
		if err != nil {
			t.Fatalf("Frame() error = %v", err)
		}
		fg := ansimate.PaletteVGA[defaultFG]
		if got := img.At(0, 24); got != fg {
			t.Fatalf("pixel (0,24) = %v, want %v", got, fg)
		}
		if got := img.At(0, 40); got != fg {
			t.Fatalf("pixel (0,40) = %v, want %v", got, fg)
		}
	})

	t.Run("erase line K", func(t *testing.T) {
		t.Parallel()

		src := []byte{0x9b, '7', 'm', ' ', ' ', '\r', 0x9b, '0', 'm', 0x9b, 'K'}
		img, err := ansimate.Frame(bytes.NewReader(src), cfg)
		if err != nil {
			t.Fatalf("Frame() error = %v", err)
		}
		bg := ansimate.PaletteVGA[defaultBG]
		if got := img.At(0, 0); got != bg {
			t.Fatalf("pixel (0,0) = %v, want %v", got, bg)
		}
	})

	t.Run("save and restore cursor", func(t *testing.T) {
		t.Parallel()

		src := []byte{0x9b, '2', ';', '3', 'H', 0x9b, 's', 0x9b, '5', ';', '5', 'H', 0x9b, 'u', 0x9b, '7', 'm', ' '}
		img, err := ansimate.Frame(bytes.NewReader(src), cfg)
		if err != nil {
			t.Fatalf("Frame() error = %v", err)
		}
		fg := ansimate.PaletteVGA[defaultFG]
		if got := img.At(2*glyphW, 2*glyphH); got != fg {
			t.Fatalf("restored cursor pixel = %v, want %v", got, fg)
		}
	})
}
