package ui

import (
	"image/color"
	"math"
	"math/rand/v2"
)

// Standing objects. Each draws with its origin at its ground point, y up is
// negative, sizes in hex radii.

func dropShadow(p pen, w float64) {
	p.ellipse(w*0.15, 0.005, w*0.6, w*0.18, shadow)
}

// spruce: a dark, layered Småland spruce, lit from the upper left.
func spruce(p pen, h float64) {
	w := h * 0.42
	dropShadow(p, w)
	p.rect(-0.012, -0.05, 0.024, 0.05, trunk)
	if p.simple { // a stem and a triangle
		p.poly(spruceLight, 0, -0.04-h*0.9, 0, -0.04, -w/2, -0.04)
		p.poly(spruceDark, 0, -0.04-h*0.9, w/2, -0.04, 0, -0.04)
		return
	}
	const tiers = 4
	for k := range tiers {
		f := float64(k) / tiers
		bottom := -0.04 - f*h*0.62
		top := bottom - h*0.42
		half := w / 2 * (1 - f*0.72)
		p.poly(spruceLight, 0, top, 0, bottom, -half, bottom)
		p.poly(spruceDark, 0, top, half, bottom, 0, bottom)
		// Drooping branch tips.
		p.poly(spruceDark, -half, bottom, -half*0.6, bottom-0.012, -half*0.75, bottom+0.012)
	}
}

// pine: a tall, red-barked Scots pine with a flat, clumpy crown.
func pine(p pen, h float64, rng *rand.Rand) {
	dropShadow(p, h*0.35)
	p.rect(-0.016, -h*0.75, 0.032, h*0.75, pineBark)
	if p.simple { // a stem and a crown
		p.ellipse(-0.005, -h*0.84, 0.12, 0.075, pineCrown)
		return
	}
	p.rect(0.002, -h*0.75, 0.014, h*0.75, pineBarkDk)
	p.line(0, -h*0.55, -0.06, -h*0.68, 0.01, pineBarkDk)
	clumps := [][3]float64{{-0.07, -h * 0.8, 0.075}, {0.06, -h * 0.84, 0.07}, {0, -h * 0.95, 0.065}, {-0.02, -h * 0.72, 0.05}}
	for _, c := range clumps {
		p.ellipse(c[0], c[1], c[2], c[2]*0.62, pineCrown)
	}
	for _, c := range clumps {
		p.ellipse(c[0]-c[2]*0.25, c[1]-c[2]*0.2, c[2]*0.55, c[2]*0.3, pineCrownLt)
	}
	_ = rng
}

// birch: white bark with dark marks and a light, airy crown.
func birch(p pen, h float64, rng *rand.Rand) {
	dropShadow(p, h*0.3)
	p.rect(-0.012, -h*0.7, 0.024, h*0.7, birchBark)
	for range 4 {
		y := -h * (0.08 + rng.Float64()*0.55)
		p.rect(-0.012, y, 0.012+rng.Float64()*0.012, 0.008, birchMark)
	}
	if p.simple { // a stem and a crown
		p.ellipse(0, -h*0.82, 0.12, 0.11, birchLeafDk)
		p.ellipse(-0.012, -h*0.84, 0.095, 0.085, birchLeaf)
		return
	}
	p.line(0, -h*0.45, 0.06, -h*0.6, 0.008, birchBark)
	blobs := [][3]float64{{-0.06, -h * 0.68, 0.07}, {0.06, -h * 0.72, 0.07}, {0, -h * 0.85, 0.075}, {-0.03, -h * 0.98, 0.05}, {0.05, -h * 0.92, 0.05}}
	for _, b := range blobs {
		p.ellipse(b[0], b[1], b[2], b[2]*0.8, birchLeafDk)
	}
	for _, b := range blobs {
		p.ellipse(b[0]-0.01, b[1]-0.012, b[2]*0.8, b[2]*0.65, birchLeaf)
	}
	for _, b := range blobs[:3] {
		p.ellipse(b[0]-b[2]*0.3, b[1]-b[2]*0.35, b[2]*0.35, b[2]*0.25, birchLeafLt)
	}
}

// boulder: a rounded granite boulder, optionally with moss on top.
func boulder(p pen, size float64, withMoss bool, rng *rand.Rand) {
	dropShadow(p, size)
	const n = 9
	xy := make([]float64, 0, 2*n)
	for i := range n {
		a := math.Pi + math.Pi*float64(i)/(n-1) // upper half
		rr := size * (0.85 + rng.Float64()*0.3)
		xy = append(xy, math.Cos(a)*rr, math.Sin(a)*rr*0.75)
	}
	p.poly(rockMid, xy...)
	p.ellipse(-size*0.2, -size*0.45, size*0.5, size*0.25, rockLit)
	p.ellipse(size*0.45, -size*0.2, size*0.3, size*0.2, rockDark)
	if withMoss {
		p.ellipse(-size*0.1, -size*0.62, size*0.45, size*0.14, moss)
	} else {
		p.circle(-size*0.35, -size*0.3, size*0.08, lichen)
		p.circle(size*0.1, -size*0.5, size*0.06, lichen)
	}
}

// berries: a low lingonberry patch.
func berries(p pen, rng *rand.Rand) {
	p.ellipse(0, -0.01, 0.06, 0.025, mossDark)
	for range 5 {
		p.circle(rng.Float64()*0.09-0.045, -0.015-rng.Float64()*0.02, 0.009, lingonberry)
	}
}

func flowers(p pen, rng *rand.Rand, colors ...color.Color) {
	for range 4 {
		c := colors[rng.IntN(len(colors))]
		x, y := rng.Float64()*0.1-0.05, -rng.Float64()*0.03
		p.line(x, y+0.02, x, y, 0.005, grassBlade)
		p.circle(x, y, 0.009, c)
	}
}

// stook: a sheaf stook (sädesskyl) drying in the field.
func stookProp(p pen) {
	dropShadow(p, 0.07)
	p.poly(stook, -0.045, 0, 0, -0.11, 0.0, 0)
	p.poly(stookDark, 0, -0.11, 0.045, 0, 0, 0)
	p.line(-0.03, -0.045, 0.03, -0.045, 0.008, stookDark)
	p.line(0, -0.11, -0.012, -0.13, 0.006, stook)
	p.line(0, -0.11, 0.012, -0.132, 0.006, stookDark)
}

// fieldStone: one stone in a dry-stone wall (stenmur).
func fieldStone(p pen, w float64, rng *rand.Rand) {
	shade := []color.Color{rockLit, rockMid, rockMid, rockDark}[rng.IntN(4)]
	p.ellipse(0, -w*0.35, w*0.5, w*0.38, shade)
	p.ellipse(-w*0.12, -w*0.5, w*0.25, w*0.14, rockLit)
}

// cairn: a clearance cairn (odlingsröse), stones piled from the fields.
func cairn(p pen, rng *rand.Rand) {
	dropShadow(p, 0.16)
	rows := []struct {
		n    int
		y, w float64
	}{{5, 0, 0.055}, {4, -0.045, 0.05}, {2, -0.085, 0.045}}
	for _, row := range rows {
		for i := range row.n {
			x := (float64(i) - float64(row.n-1)/2) * row.w * 0.85
			fieldStone(p.at(x, row.y), row.w, rng)
		}
	}
}

// fenceSection: one span of a gärdesgård, the traditional roundpole fence
// of Småland: poles laid at a slant, held between pairs of upright stakes.
func fenceSection(p pen, withStakes bool) {
	p.line(-0.035, -0.01, 0.035, -0.085, 0.011, fenceWood)
	p.line(-0.035, -0.035, 0.035, -0.11, 0.009, fenceWoodDk)
	if withStakes {
		p.line(-0.006, 0.006, -0.006, -0.125, 0.008, fenceWoodDk)
		p.line(0.008, 0.004, 0.008, -0.13, 0.008, fenceWood)
		p.line(-0.01, -0.06, 0.012, -0.066, 0.005, fenceWoodDk) // withy band
	}
}

// woodpile: split firewood stacked against a wall.
func woodpile(p pen) {
	dropShadow(p, 0.08)
	for row := range 3 {
		n := 4 - row
		for i := range n {
			x := (float64(i) - float64(n-1)/2) * 0.03
			y := -0.015 - float64(row)*0.026
			p.circle(x, y, 0.016, firewoodDk)
			p.circle(x-0.002, y-0.002, 0.012, firewood)
		}
	}
}

// wellSweep: a brunnsvipp, the counterweighted well pole.
func wellSweep(p pen) {
	dropShadow(p, 0.12)
	// Well curb.
	box(p, -0.05, 0, 0.1, 0.045, 0.05, timber, timberDark, timberLog)
	// Post and pole.
	p.line(0.1, 0, 0.1, -0.28, 0.016, fenceWoodDk)
	p.line(-0.03, -0.15, 0.3, -0.38, 0.011, fenceWood)
	p.circle(0.27, -0.36, 0.022, chimneyStone) // counterweight stone
	// Rope and bucket.
	p.line(-0.03, -0.15, -0.03, -0.07, 0.004, fenceWoodDk)
	p.rect(-0.045, -0.075, 0.03, 0.03, timberDark)
}

// box draws a log-built box in oblique three-quarter view: the long front
// wall faces the viewer and the gable side recedes to the upper right.
// (x0, 0) is the front wall's bottom-left corner.
func box(p pen, x0, _ float64, w, h, d float64, front, side, logs color.Color) (dx, dy float64) {
	dx, dy = d*0.55, -d*0.45
	p.rect(x0, -h, w, h, front)
	p.poly(side, x0+w, 0, x0+w+dx, dy, x0+w+dx, dy-h, x0+w, -h)
	n := max(2, int(h/0.03))
	for i := 1; i < n; i++ {
		y := -h * float64(i) / float64(n)
		p.line(x0, y, x0+w, y, 0.005, logs)
		p.line(x0+w, y, x0+w+dx, y+dy, 0.005, logs)
	}
	return dx, dy
}

// logEnds draws the protruding log ends at a corner (knuttimring).
func logEnds(p pen, x, h float64, clr color.Color) {
	n := max(2, int(h/0.03))
	for i := range n {
		y := -h * (float64(i) + 0.5) / float64(n)
		p.ellipse(x, y, 0.014, 0.011, clr)
	}
}

type cottageStyle struct {
	front, side, logs, ends color.Color
}

var (
	redCottage    = cottageStyle{faluRed, faluRedDark, faluRedLog, faluRedEnd}
	timberCottage = cottageStyle{timber, timberDark, timberLog, timberEnd}
)

// cottage: a low log cottage with a sod roof, a small window, a door and a
// stone chimney, in the manner of a 1600s–1700s Småland stuga.
func cottage(p pen, w, h, d float64, s cottageStyle, chimney bool) {
	x0 := -w / 2
	dx, dy := d*0.55, -d*0.45
	// Ground shadow towards the lower right.
	p.poly(shadow, x0+0.02, 0.01, x0+w+0.05, 0.01, x0+w+dx+0.06, dy+0.01, x0+dx+0.02, dy)

	box(p, x0, 0, w, h, d, s.front, s.side, s.logs)
	logEnds(p, x0-0.008, h, s.ends)
	logEnds(p, x0+w+0.006, h, s.ends)

	// Window with unpainted frame and a cross bar.
	wx, wy, ww, wh := x0+w*0.18, -h*0.72, w*0.16, h*0.34
	p.rect(wx-0.008, wy-0.008, ww+0.016, wh+0.016, windowFrame)
	p.rect(wx, wy, ww, wh, windowGlass)
	p.line(wx+ww/2, wy, wx+ww/2, wy+wh, 0.005, windowFrame)
	p.line(wx, wy+wh/2, wx+ww, wy+wh/2, 0.005, windowFrame)
	// Door.
	p.rect(x0+w*0.6-0.006, -h*0.78-0.006, w*0.15+0.012, h*0.78+0.006, s.logs)
	p.rect(x0+w*0.6, -h*0.78, w*0.15, h*0.78, door)
	p.circle(x0+w*0.6+w*0.12, -h*0.4, 0.005, windowFrame)

	// Gable.
	rh := d * 0.55
	gx, gy := x0+w+dx/2, dy/2-h-rh
	p.poly(s.side, x0+w, -h, x0+w+dx, dy-h, gx, gy)
	p.line(x0+w+dx*0.3, dy*0.3-h-rh*0.3, x0+w+dx*0.7, dy*0.7-h-rh*0.3, 0.005, s.logs)

	// Sod roof: front plane with an eave of birch bark, the sod thickness on
	// the gable edge, and grass along the ridge.
	ov := 0.03
	ax, ay := x0-ov, -h+0.012
	bx, by := x0+w+ov*0.4, -h+0.012
	cx2, cy2 := gx+ov*0.4, gy
	ex, ey := x0+dx/2-ov, gy
	p.poly(sod, ax, ay, bx, by, cx2, cy2, ex, ey)
	p.poly(sodDark, bx, by, cx2, cy2, x0+w+dx+ov*0.4, dy-h+0.012, x0+w+dx+ov*0.4, dy-h+0.03, cx2, cy2+0.018, bx, by+0.018)
	p.line(ax, ay+0.004, bx, by+0.004, 0.014, birchEave)
	for i := range 9 {
		t := (float64(i) + 0.5) / 9
		x := ex + (cx2-ex)*t
		p.line(x, gy, x-0.012, gy-0.025, 0.006, sodLight)
		p.line(x, gy, x+0.01, gy-0.022, 0.006, sod)
		ex2 := ax + (bx-ax)*t
		p.line(ex2, ay, ex2-0.006, ay-0.018, 0.005, sodLight)
	}
	p.ellipse(x0+w*0.3, (ay+gy)/2, w*0.12, 0.012, sodLight)

	if chimney {
		chx := x0 + w*0.42 + dx/2
		p.rect(chx-0.022, gy-0.06, 0.044, 0.08, chimneyStone)
		p.rect(chx-0.028, gy-0.07, 0.056, 0.014, chimneyTop)
	}
}

// harbre: a two-storey storehouse on stone footings, the upper floor
// overhanging, roofed with sod.
func harbre(p pen) {
	w, d := 0.17, 0.14
	x0 := -w / 2
	dx, dy := d*0.55, -d*0.45
	p.poly(shadow, x0, 0.01, x0+w+0.06, 0.01, x0+w+dx+0.06, dy+0.01, x0+dx, dy)
	// Footing stones at the corners.
	for _, fx := range []float64{x0 + 0.01, x0 + w - 0.01, x0 + w + dx - 0.01} {
		fy := 0.0
		if fx > x0+w {
			fy = dy
		}
		p.ellipse(fx, fy-0.012, 0.02, 0.014, rockMid)
	}
	lower := 0.1
	lp := p.at(0, -0.025)
	box(lp, x0, 0, w, lower, d, timber, timberDark, timberLog)
	lp.rect(x0+w*0.55, -lower*0.8, w*0.2, lower*0.8, door)
	// Overhanging upper floor.
	up := p.at(0, -0.025-lower)
	uw := w + 0.05
	box(up, -uw/2, 0, uw, 0.09, d+0.03, timber, timberDark, timberLog)
	logEnds(up, -uw/2-0.006, 0.09, timberEnd)
	// Roof.
	ud := d + 0.03
	udx, udy := ud*0.55, -ud*0.45
	rh := ud * 0.6
	gx, gy := uw/2+udx/2, udy/2-0.09-rh
	up.poly(timberDark, uw/2, -0.09, uw/2+udx, udy-0.09, gx, gy)
	up.poly(sod, -uw/2-0.02, -0.08, uw/2+0.01, -0.08, gx+0.01, gy, -uw/2+udx/2-0.02, gy)
	up.line(-uw/2-0.02, -0.077, uw/2+0.01, -0.077, 0.011, birchEave)
	up.line(-uw/2+udx/2-0.02, gy, gx+0.01, gy, 0.012, sodLight)
}

// stoneWalls returns the dry-stone wall (stenmur) along each edge in
// c.wall, laid along the lie of the land rather than ruler-straight, with
// a gap here and there and where a road, path or canal goes through.
func stoneWalls(p pen, rng *rand.Rand, c tileCtx) []prop {
	var props []prop
	add := func(x, y float64, f func(pen)) {
		q := p.at(x, y)
		props = append(props, prop{y, func() { f(q) }})
	}
	for d := range 6 {
		if !c.wall[d] {
			continue
		}
		off := wobble(rng, 0.025)
		for t := 0.04; t < 0.97; t += 0.07 {
			x, y := alongEdge(d, t, 0.9+off(t))
			if rng.Float64() < 0.08 || c.edgeWay(d, t) || c.onCanal(x, y, 0.03) {
				continue
			}
			r := rand.New(rand.NewPCG(rng.Uint64(), 0))
			w := 0.045 + rng.Float64()*0.02
			add(x, y, func(q pen) { fieldStone(q, w, r) })
			if rng.Float64() < 0.5 {
				r2 := rand.New(rand.NewPCG(rng.Uint64(), 0))
				add(x+0.015, y+0.001, func(q pen) { fieldStone(q.at(0, -0.035), 0.04, r2) })
			}
		}
	}
	return props
}
