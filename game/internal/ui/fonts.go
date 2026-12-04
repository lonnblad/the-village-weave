package ui

import (
	"bytes"
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/text/v2"
	"golang.org/x/image/font/gofont/gobold"
	"golang.org/x/image/font/gofont/goregular"
)

// fontFace is the face type the UI draws text with.
type fontFace = text.Face

// fonts are the UI's faces. They are rasterized at the display scale, so
// text stays sharp; sizes are given in design units.
type fonts struct {
	title  *text.GoTextFace
	button *text.GoTextFace
	small  *text.GoTextFace
	scale  float64
}

const titleSize, buttonSize, smallSize = 56, 28, 18

// setScale resizes the faces for a display scale of s pixels per design
// unit.
func (f *fonts) setScale(s float64) {
	if s == f.scale {
		return
	}
	f.scale = s
	f.title.Size = titleSize * s
	f.button.Size = buttonSize * s
	f.small.Size = smallSize * s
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
	f := &fonts{
		title:  &text.GoTextFace{Source: bold},
		button: &text.GoTextFace{Source: regular},
		small:  &text.GoTextFace{Source: regular},
	}
	f.setScale(1)
	return f, nil
}

// drawCentered draws s centered on (x, y), in design units.
func drawCentered(dst *ebiten.Image, s string, face text.Face, x, y float64, clr color.Color) {
	op := &text.DrawOptions{}
	op.GeoM.Translate(math.Round(dp(x)), math.Round(dp(y)))
	op.ColorScale.ScaleWithColor(clr)
	op.PrimaryAlign = text.AlignCenter
	op.SecondaryAlign = text.AlignCenter
	text.Draw(dst, s, face, op)
}

// measure returns the width of s in face, in design units.
func measure(s string, face fontFace) float64 {
	w, _ := text.Measure(s, face, 0)
	return w / disp.s
}
