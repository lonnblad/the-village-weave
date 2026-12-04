package ui

import (
	"image"
	"image/color"
	"math"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/vector"
)

// The game draws at the window's real pixel size, so nothing is stretched
// and blurred on large windows or high-DPI screens.
//
// Menus, cards and labels are laid out in design units: a 1280×800 screen
// (ScreenWidth × ScreenHeight) scaled uniformly to fit the window. The
// design area grows in one direction when the window's shape differs, so
// layouts anchor to its edges and middle. The board itself works in
// pixels, with its zoom multiplied by the display scale.

// display is the current window: its size in pixels, and the design units.
type display struct {
	s      float64 // pixels per design unit
	w, h   float64 // window size in design units
	pw, ph int     // window size in pixels
}

var disp = display{s: 1, w: ScreenWidth, h: ScreenHeight, pw: ScreenWidth, ph: ScreenHeight}

// resize updates the display for a window of outW × outH device-independent
// pixels and returns its size in pixels.
func (d *display) resize(outW, outH int) (pw, ph int) {
	dsf := ebiten.Monitor().DeviceScaleFactor()
	*d = fit(max(1, int(math.Round(float64(outW)*dsf))), max(1, int(math.Round(float64(outH)*dsf))))
	return d.pw, d.ph
}

// fit returns the display for a window of pw × ph pixels: the design
// screen scaled uniformly to fit, extended in one direction to fill it.
func fit(pw, ph int) display {
	s := math.Min(float64(pw)/ScreenWidth, float64(ph)/ScreenHeight)
	return display{s: s, w: float64(pw) / s, h: float64(ph) / s, pw: pw, ph: ph}
}

// dp converts design units to pixels.
func dp(v float64) float64 { return v * disp.s }

// cursor returns the mouse position in design units.
func cursor() image.Point {
	x, y := ebiten.CursorPosition()
	return image.Pt(int(float64(x)/disp.s), int(float64(y)/disp.s))
}

// fillRect, strokeRect and fillCircle draw in design units.
func fillRect(dst *ebiten.Image, x, y, w, h float64, clr color.Color) {
	vector.FillRect(dst, float32(dp(x)), float32(dp(y)), float32(dp(w)), float32(dp(h)), clr, true)
}

func strokeRect(dst *ebiten.Image, x, y, w, h, width float64, clr color.Color) {
	vector.StrokeRect(dst, float32(dp(x)), float32(dp(y)), float32(dp(w)), float32(dp(h)), float32(dp(width)), clr, true)
}

func fillCircle(dst *ebiten.Image, x, y, r float64, clr color.Color) {
	vector.FillCircle(dst, float32(dp(x)), float32(dp(y)), float32(dp(r)), clr, true)
}

// rectF returns r's corners as floats, for drawing a design-unit rectangle.
func rectF(r image.Rectangle) (x, y, w, h float64) {
	return float64(r.Min.X), float64(r.Min.Y), float64(r.Dx()), float64(r.Dy())
}
