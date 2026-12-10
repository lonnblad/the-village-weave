package ui

import (
	"image/color"
	"math"
	"math/rand/v2"
)

// The grown homesteads (see core.Farmstead and core.Forestry): a croft that
// tools have grown into a gård shows it. The farm croft's stuga gives way
// to a two-storey mangårdsbyggnad with white corners and a porch, a long
// barn with a ramp up to its threshing floor, and sheep in a fenced hage;
// the forest croft becomes a skogsgård with a timber house, a horse at the
// timber sled and a woodshed stacked full.

// manor: a mangårdsbyggnad, the farm's two-storey main house in falu red
// with white corner boards and window frames, a porch at the door and a
// roof of red tiles with a chimney at each end.
func manor(p pen) {
	const w, h, d = 0.3, 0.19, 0.17
	x0 := -w / 2
	roof := [3]color.RGBA{roofTile, roofTileDark, roofTileLight}
	rx0, rx1, ry := gableBox(p, x0, w, h, d, 0.5, faluRed, roof)
	dx, dy := d*0.55, -d*0.45
	// White corner boards and the band between the storeys.
	for _, x := range []float64{x0, x0 + w} {
		p.line(x, 0, x, -h, 0.012, townWhite)
	}
	p.line(x0+w+dx, dy, x0+w+dx, dy-h, 0.01, townWhite)
	p.line(x0, -h*0.5, x0+w, -h*0.5, 0.005, faluRedDark)
	// Two rows of white-framed windows, the door in the middle below.
	for row, y := range []float64{-h * 0.88, -h * 0.4} {
		for i := range 4 {
			if row == 1 && (i == 1 || i == 2) {
				continue // the porch
			}
			x := x0 + w*(0.08+0.24*float64(i))
			p.rect(x-0.007, y-0.007, 0.044, 0.064, townWhite)
			p.rect(x, y, 0.03, 0.05, windowGlass)
			p.line(x+0.015, y, x+0.015, y+0.05, 0.004, townWhite)
		}
	}
	// The porch (farstukvist): a small white gable over the door, on steps.
	px := -0.035
	p.rect(px-0.012, -0.012, 0.094, 0.012, rockMid)
	p.rect(px, -0.1, 0.07, 0.088, townWhite)
	p.rect(px+0.015, -0.085, 0.04, 0.073, door)
	p.poly(roofTileDark, px-0.012, -0.1, px+0.035, -0.135, px+0.082, -0.1)
	p.poly(townWhite, px+0.006, -0.103, px+0.035, -0.125, px+0.064, -0.103)
	// Chimneys at both ends of the ridge.
	for _, x := range []float64{rx0 + 0.03, rx1 - 0.03} {
		p.rect(x-0.015, ry-0.05, 0.03, 0.06, chimneyBrick)
		p.rect(x-0.019, ry-0.056, 0.038, 0.01, chimneyStone)
	}
}

// loge: the gård's long barn, red boards with white trim round its great
// doors, and an earth ramp (logbro) up to the threshing floor.
func loge(p pen) {
	const w, h, d = 0.3, 0.14, 0.18
	x0 := -w / 2
	roof := [3]color.RGBA{roofBoard, roofBoardDark, roofBoardLight}
	gableBox(p, x0, w, h, d, 0.55, faluRedDark, roof)
	for x := x0 + 0.02; x < x0+w; x += 0.022 {
		p.line(x, 0, x, -h, 0.003, faluRedLog)
	}
	// The great doors, trimmed white, with a cross brace.
	dw, dh := 0.11, 0.11
	p.rect(-dw/2-0.008, -dh-0.008, dw+0.016, dh+0.008, townWhite)
	p.rect(-dw/2, -dh, dw, dh, faluRed)
	p.line(0, -dh, 0, 0, 0.005, townWhite)
	p.line(-dw/2, 0, 0, -dh, 0.004, townWhite)
	p.line(dw/2, 0, 0, -dh, 0.004, townWhite)
	// The ramp up to them, edged with stones.
	p.poly(dirt, -dw/2-0.01, 0.0, dw/2+0.01, 0.0, dw/2+0.04, 0.06, -dw/2-0.04, 0.06)
	for _, x := range []float64{-dw/2 - 0.03, dw/2 + 0.03} {
		p.ellipse(x, 0.045, 0.016, 0.01, rockMid)
		p.ellipse(x*0.9, 0.02, 0.013, 0.009, rockMid)
	}
}

// hage: a small pasture inside a pole fence (gärdsgård), with sheep.
func hage(p pen, rng *rand.Rand) {
	const w, h = 0.2, 0.075
	p.ellipse(0, 0, w*1.05, h*1.1, meadow)
	// Fence: the back rails first, the sheep, then the front rails.
	rail := func(a0, a1 float64) {
		for i := 0; i <= 8; i++ {
			t := a0 + (a1-a0)*float64(i)/8
			x, y := w*cosT(t), h*sinT(t)
			p.line(x, y, x, y-0.035, 0.006, fenceWoodDk)
			if i > 0 {
				t0 := a0 + (a1-a0)*float64(i-1)/8
				x0, y0 := w*cosT(t0), h*sinT(t0)
				p.line(x0, y0-0.022, x, y-0.022, 0.004, fenceWood)
				p.line(x0, y0-0.012, x, y-0.012, 0.004, fenceWood)
			}
		}
	}
	rail(0.5, 1) // the back half (angles in turns, 0.5..1 is the far side)
	for i := range 3 {
		sx := -0.1 + float64(i)*0.09 + rng.Float64()*0.02
		sy := -0.01 + rng.Float64()*0.03
		sheep(p.at(sx, sy), rng.IntN(2) == 0)
	}
	rail(0, 0.5)
}

// sheep: a white sheep with a dark face, facing left or right.
func sheep(p pen, left bool) {
	k := 1.0
	if left {
		k = -1
	}
	p.ellipse(0.004, 0.002, 0.026, 0.008, shadow)
	p.line(-0.012, 0, -0.012, -0.012, 0.004, mineDark)
	p.line(0.012, 0, 0.012, -0.012, 0.004, mineDark)
	p.ellipse(0, -0.022, 0.024, 0.016, townWhite)
	p.ellipse(-0.006, -0.028, 0.012, 0.008, flowerWhite)
	p.ellipse(k*0.026, -0.026, 0.008, 0.009, mineDark)
}

// timberSled: a horse at the timber sled, loaded with long logs to haul.
func timberSled(p pen) {
	dropShadow(p, 0.12)
	// The sled and its logs.
	p.line(-0.14, 0, 0.02, 0, 0.006, fenceWoodDk)
	for i := range 3 {
		y := -0.012 - float64(i%2)*0.016 - float64(i/2)*0.016
		x := -0.13 + float64(i%2)*0.01
		p.rect(x, y-0.008, 0.15, 0.016, firewoodDk)
		p.ellipse(x, y, 0.007, 0.008, timberEnd)
	}
	// Shafts and the horse.
	p.line(0.02, -0.01, 0.07, -0.03, 0.004, fenceWoodDk)
	hx := 0.1
	for _, x := range []float64{hx - 0.025, hx - 0.015, hx + 0.02, hx + 0.03} {
		p.line(x, 0, x, -0.035, 0.007, horseDark)
	}
	p.ellipse(hx, -0.045, 0.038, 0.02, horse)
	p.line(hx+0.03, -0.05, hx+0.05, -0.075, 0.016, horse)
	p.ellipse(hx+0.058, -0.078, 0.016, 0.01, horse)
	p.line(hx+0.028, -0.06, hx+0.045, -0.083, 0.006, horseDark) // mane
	p.line(hx-0.038, -0.045, hx-0.048, -0.02, 0.006, horseDark) // tail
}

// vedbod: an open woodshed under a lean-to roof, stacked full of
// firewood.
func vedbod(p pen) {
	const w, h, d = 0.2, 0.11, 0.1
	x0 := -w / 2
	dx, dy := d*0.55, -d*0.45
	p.poly(shadow, x0+0.02, 0.01, x0+w+0.05, 0.01, x0+w+dx+0.05, dy+0.01, x0+dx, dy)
	p.poly(timberDark, x0+dx, dy, x0+w+dx, dy, x0+w+dx, dy-h-0.02, x0+dx, dy-h-0.02)
	p.poly(timberLog, x0+w, 0, x0+w+dx, dy, x0+w+dx, dy-h-0.02, x0+w, -h)
	for row := range 4 {
		for i := range 7 {
			x := x0 + 0.02 + float64(i)*0.026 + float64(row%2)*0.008
			y := -0.012 - float64(row)*0.022
			p.circle(x, y, 0.011, firewoodDk)
			p.circle(x-0.001, y-0.001, 0.008, firewood)
		}
	}
	for _, x := range []float64{x0 + 0.005, x0 + w - 0.005} {
		p.line(x, 0, x, -h, 0.01, fenceWoodDk)
	}
	p.poly(roofBoard, x0-0.02, -h+0.01, x0+w+0.015, -h+0.01, x0+w+dx+0.015, dy-h-0.02, x0+dx-0.02, dy-h-0.02)
	p.line(x0-0.02, -h+0.012, x0+w+0.015, -h+0.012, 0.007, roofBoardDark)
}

// cosT and sinT take an angle in turns.
func cosT(t float64) float64 { return math.Cos(2 * math.Pi * t) }
func sinT(t float64) float64 { return math.Sin(2 * math.Pi * t) }
