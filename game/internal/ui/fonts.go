package ui

import (
	"bytes"
	"image/color"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"golang.org/x/image/font/gofont/gobold"
	"golang.org/x/image/font/gofont/goregular"
)

// fontFace is the face type the UI draws text with.
type fontFace = text.Face

type fonts struct {
	title  fontFace
	button fontFace
	small  fontFace
}

func loadFonts() (*fonts, error) {
	regular, err := text.NewGoTextFaceSource(bytes.NewReader(goregular.TTF))
	if err != nil {
		return nil, err
	}
	bold, err := text.NewGoTextFaceSource(bytes.NewReader(gobold.TTF))
	if err != nil {
		return nil, err
	}
	return &fonts{
		title:  &text.GoTextFace{Source: bold, Size: 56},
		button: &text.GoTextFace{Source: regular, Size: 28},
		small:  &text.GoTextFace{Source: regular, Size: 18},
	}, nil
}

// drawCentered draws s centered on (x, y).
func drawCentered(dst *ebiten.Image, s string, face text.Face, x, y float64, clr color.Color) {
	op := &text.DrawOptions{}
	op.GeoM.Translate(x, y)
	op.ColorScale.ScaleWithColor(clr)
	op.PrimaryAlign = text.AlignCenter
	op.SecondaryAlign = text.AlignCenter
	text.Draw(dst, s, face, op)
}

// measure returns the width of s in face.
func measure(s string, face fontFace) float64 {
	w, _ := text.Measure(s, face, 0)
	return w
}
