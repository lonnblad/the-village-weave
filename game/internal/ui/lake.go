package ui

import (
	"math"
	"math/rand/v2"

	"github.com/hajimehoshi/ebiten/v2"
)

// The lake the board sits on. Its pattern (deeper patches and wave marks)
// repeats seamlessly and moves with the board when it is panned, so the
// water stays put under the land. Glints come and go across it, slowly,
// so it looks alive.

// lakeTile is the size of the repeating pattern, in design units.
const lakeTile = 640

// glint is a spark of sunlight on a wave: where it is in the pattern, and
// when and how fast it comes and goes.
type glint struct {
	x, y, phase, speed, size float64
}

type lake struct {
	img    *ebiten.Image // the pattern, at the display's scale
	spark  *ebiten.Image // one glint, drawn scaled
	scale  float64
	glints []glint
	frame  int
}

// prepare paints the pattern for the display's current scale.
func (l *lake) prepare() {
	if l.img != nil && l.scale == disp.s {
		return
	}
	if l.img != nil {
		l.img.Deallocate()
		l.spark.Deallocate()
	}
	l.scale = disp.s
	n := int(math.Ceil(lakeTile * disp.s))
	l.img = ebiten.NewImage(n, n)
	l.img.Fill(lakeBase)
	p := pen{dst: l.img, u: float64(n) / lakeTile, sy: 1}
	rng := rand.New(rand.NewPCG(7, 7))
	// Each shape is painted again across the pattern's edges, so the
	// pattern joins up with itself.
	wrapped := func(x, y, reach float64, paint func(x, y float64)) {
		for _, dx := range []float64{-lakeTile, 0, lakeTile} {
			for _, dy := range []float64{-lakeTile, 0, lakeTile} {
				if x+dx > -reach && x+dx < lakeTile+reach && y+dy > -reach && y+dy < lakeTile+reach {
					paint(x+dx, y+dy)
				}
			}
		}
	}
	for range 7 {
		x, y := rng.Float64()*lakeTile, rng.Float64()*lakeTile
		rx, ry := 60+rng.Float64()*120, 20+rng.Float64()*40
		wrapped(x, y, rx, func(x, y float64) { p.ellipse(x, y, rx, ry, lakeDeep) })
	}
	for range 45 {
		x, y := rng.Float64()*lakeTile, rng.Float64()*lakeTile
		w := 10 + rng.Float64()*22
		wrapped(x, y, w, func(x, y float64) { p.polyline(2, lakeWave, x, y, x+w/2, y-3, x+w, y) })
	}
	l.glints = l.glints[:0]
	for range 28 {
		l.glints = append(l.glints, glint{
			x: rng.Float64() * lakeTile, y: rng.Float64() * lakeTile,
			phase: rng.Float64() * 2 * math.Pi, speed: 0.6 + rng.Float64()*0.8,
			size: 0.6 + rng.Float64()*0.6,
		})
	}
	// The glint: a short bright arc, drawn once at twice its usual size.
	sw, sh := int(math.Ceil(32*disp.s)), int(math.Ceil(10*disp.s))
	l.spark = ebiten.NewImage(sw, sh)
	sp := pen{dst: l.spark, u: disp.s, sy: 1}
	sp.polyline(2.6, lakeGlint, 3, 7, 16, 2.5, 29, 7)
}

// draw fills dst with the lake, its pattern shifted by (ox, oy) pixels so
// it moves with the board. Each call is a frame: the glints move on.
func (l *lake) draw(dst *ebiten.Image, ox, oy float64) {
	l.prepare()
	l.frame++
	n := float64(l.img.Bounds().Dx())
	sx := math.Mod(ox, n)
	if sx > 0 {
		sx -= n
	}
	sy := math.Mod(oy, n)
	if sy > 0 {
		sy -= n
	}
	w, h := float64(dst.Bounds().Dx()), float64(dst.Bounds().Dy())
	t := float64(l.frame) / 60
	k := n / lakeTile // pixels per design unit
	for y := sy; y < h; y += n {
		for x := sx; x < w; x += n {
			op := &ebiten.DrawImageOptions{}
			op.GeoM.Translate(x, y)
			dst.DrawImage(l.img, op)
			for _, g := range l.glints {
				// Each glint shows for a short while, then rests.
				a := math.Sin(t*g.speed + g.phase)
				if a < 0.55 {
					continue
				}
				a = (a - 0.55) / 0.45
				op := &ebiten.DrawImageOptions{}
				op.GeoM.Scale(g.size*0.5*(0.7+0.3*a), g.size*0.5)
				op.GeoM.Translate(x+g.x*k+math.Sin(t*0.3+g.phase)*3*k, y+g.y*k)
				op.ColorScale.ScaleAlpha(float32(a))
				dst.DrawImage(l.spark, op)
			}
		}
	}
}
