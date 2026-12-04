package ui

import (
	"image/color"
	"math"
	"math/rand/v2"

	"github.com/lonnblad/the-village-weave/game/internal/core"
)

// Landmarks: as a town grows it builds a church, an inn and a general
// store, then a bakery and a smithy, and once it is a city a town hall on
// a large square, an apothecary and a school (see core.Town). Which centre
// holds which is decided by the board; this file draws them.
//
// The church and the town hall stand in the north-east pocket of their
// tile, the one quarter no road ever crosses, facing the square in the
// middle. Shops take ordinary house plots: they are townhouses with a sign,
// and the smithy a low tarred forge, at the edge of town where it is safe
// from fire.

const (
	hallX, hallY = 0.2, -0.3 // middle and front of a church or town hall
	bigSquare    = 0.3       // radius of the large square at the town hall
)

// hallZone reports whether ground point (x, y) is kept clear for the tile's
// church or town hall.
func (c tileCtx) hallZone(x, y float64) bool {
	switch c.site.Hall {
	case core.Church:
		// Room for a churchyard around it, open towards the street.
		return x > hallX-0.36 && x < hallX+0.37 && y > -0.68 && y < -0.1
	case core.TownHall:
		return x > hallX-0.33 && x < hallX+0.35 && y > -0.52 && y < -0.22
	}
	return false
}

// squareR is the radius of the tile's square.
func (c tileCtx) squareR() float64 {
	if c.site.Hall == core.TownHall {
		return bigSquare
	}
	return townSquare
}

// shopLots picks a house plot for each of the tile's shops: the smithy on
// the plot nearest an edge that leads out of town, the others nearest the
// middle, where the streets meet.
func shopLots(c tileCtx, lots []townLot) map[int]core.Landmark {
	out := map[int]core.Landmark{}
	pick := func(score func(l townLot) float64) int {
		best, bestScore := -1, math.Inf(-1)
		for i, l := range lots {
			if _, used := out[i]; used {
				continue
			}
			if s := score(l); s > bestScore {
				best, bestScore = i, s
			}
		}
		return best
	}
	for _, shop := range c.site.Shops {
		if shop == core.NoLandmark {
			continue
		}
		var i int
		if shop == core.Smithy {
			i = pick(func(l townLot) float64 {
				out := math.Hypot(l.x, l.y) // far from the middle
				for d := range 6 {
					if !c.townNear[d] {
						ex, ey := edgeDir(d)
						out = math.Max(out, 2+l.x*ex+l.y*ey)
					}
				}
				return out
			})
		} else {
			i = pick(func(l townLot) float64 { return -math.Hypot(l.x, l.y-0.05) })
		}
		if i >= 0 {
			out[i] = shop
		}
	}
	return out
}

// hallGround paints the ground around the tile's church or town hall.
func hallGround(p pen, c tileCtx) {
	if c.site.Hall != core.Church {
		return
	}
	// A green churchyard, and a gravel path from the tower door to the
	// street.
	p.ellipse(hallX+0.02, hallY-0.12, 0.38, 0.22, meadow)
	p.ellipse(hallX-0.1, hallY-0.05, 0.12, 0.06, meadowLight)
	p.line(hallX-0.21, hallY, hallX-0.21, hallY+0.12, 0.05, dirt)
}

// hallProps returns the tile's church or town hall, and on the large
// square, market stalls.
func hallProps(p pen, rng *rand.Rand, c tileCtx) []prop {
	var props []prop
	add := func(x, y float64, f func(pen)) {
		q := p.at(x, y)
		props = append(props, prop{y, func() { f(q) }})
	}
	switch c.site.Hall {
	case core.Church:
		add(hallX, hallY, church)
		r := rand.New(rand.NewPCG(rng.Uint64(), 0))
		add(hallX+0.36, hallY-0.08, func(q pen) { birch(q, 0.36, r) })
	case core.TownHall:
		add(hallX, hallY, townHall)
		for _, at := range [][2]float64{{-0.2, 0.12}, {0.16, 0.18}} {
			r := rand.New(rand.NewPCG(rng.Uint64(), 0))
			add(at[0], at[1], func(q pen) { marketStall(q, r) })
		}
	}
	return props
}

// gableBox draws a block with a pitched roof the way the townhouses are
// drawn: the front wall from x0 to x0+w and wallH high, the gable wall
// receding d deep up and to the right, and the roof's ridge along the
// front. It returns the ends of the ridge.
func gableBox(p pen, x0, w, wallH, d, pitch float64, wall color.RGBA, roof [3]color.RGBA) (rx0, rx1, ry float64) {
	dx, dy := d*0.55, -d*0.45
	top := -wallH
	wallDark := scale(wall, 0.8)
	p.poly(shadow, x0+0.02, 0.012, x0+w+0.05, 0.012, x0+w+dx+0.05, dy+0.01, x0+dx, dy)
	p.rect(x0, top, w, wallH, wall)
	p.poly(wallDark, x0+w, 0, x0+w+dx, dy, x0+w+dx, top+dy, x0+w, top)
	rh := d * pitch
	gx, gy := x0+w+dx/2, top+dy/2-rh
	p.poly(wallDark, x0+w, top, x0+w+dx, top+dy, gx, gy)

	ov := roofOverhang
	ax, ay := x0-ov, top+0.008
	bx, by := x0+w+ov*0.4, top+0.008
	cx, cy := gx+ov*0.4, gy
	ex, ey := x0+dx/2-ov, gy
	p.poly(roof[0], ax, ay, bx, by, cx, cy, ex, ey)
	for i := 1; i < 7; i++ {
		t := float64(i) / 7
		clr := roof[1]
		if i%2 == 0 {
			clr = roof[2]
		}
		p.line(ax+(ex-ax)*t, ay+(ey-ay)*t, bx+(cx-bx)*t, by+(cy-by)*t, 0.004, clr)
	}
	p.poly(roof[1], bx, by, cx, cy, x0+w+dx+ov*0.4, dy+top+0.008, x0+w+dx+ov*0.4, dy+top+0.02, cx, cy+0.012, bx, by+0.012)
	p.line(ex, ey, cx, cy, 0.008, roof[1])
	p.line(ax, ay+0.002, bx, by+0.002, 0.006, roof[1])
	return ex, cx, ey
}

// archWindow: a tall church window with a rounded top.
func archWindow(p pen, cx, bottom, w, h float64) {
	p.rect(cx-w/2, bottom-h+w/2, w, h-w/2, windowGlass)
	p.ellipse(cx, bottom-h+w/2, w/2, w/2, windowGlass)
	p.line(cx, bottom-h+w/2, cx, bottom, 0.003, churchShade)
}

// church: a whitewashed stone church with a steep shingled roof and a
// west tower with a tall black spire, as in Småland's countryside towns.
func church(p pen) {
	const (
		naveW, naveH, naveD = 0.3, 0.17, 0.2
		towerW, towerH      = 0.11, 0.32
	)
	shingles := [3]color.RGBA{shingle, shingleDark, shingleLight}
	nx := -0.1 // the nave's left end; the tower stands west of it
	gableBox(p, nx, naveW, naveH, naveD, 0.9, churchWhite, shingles)
	for i := range 3 {
		archWindow(p, nx+0.06+float64(i)*0.095, -0.035, 0.03, 0.09)
	}
	p.rect(nx, -0.014, naveW, 0.014, churchShade) // plinth

	// The tower, a little in front of the nave's west end.
	tx := nx - towerW + 0.01
	td := 0.1
	dx, dy := td*0.55, -td*0.45
	p.poly(shadow, tx+0.02, 0.012, tx+towerW+0.04, 0.012, tx+towerW+dx+0.04, dy+0.01, tx+dx, dy)
	p.rect(tx, -towerH, towerW, towerH, churchWhite)
	p.poly(churchShade, tx+towerW, 0, tx+towerW+dx, dy, tx+towerW+dx, dy-towerH, tx+towerW, -towerH)
	p.rect(tx, -0.014, towerW, 0.014, churchShade)
	// Door, a window and the belfry's louvred openings.
	p.rect(tx+towerW/2-0.022, -0.085, 0.044, 0.085, door)
	p.ellipse(tx+towerW/2, -0.085, 0.022, 0.018, door)
	archWindow(p, tx+towerW/2, -0.15, 0.022, 0.05)
	for _, ox := range []float64{-0.022, 0.022} {
		p.rect(tx+towerW/2+ox-0.01, -towerH+0.02, 0.02, 0.04, forgeDark)
		p.ellipse(tx+towerW/2+ox, -towerH+0.02, 0.01, 0.008, forgeDark)
	}
	// A cornice, then the spire: four steep faces rising to a point.
	p.rect(tx-0.008, -towerH-0.01, towerW+0.016, 0.012, churchShade)
	apexX, apexY := tx+towerW/2+dx/2, -towerH-0.26
	base := -towerH - 0.008
	p.poly(shingle, tx-0.008, base, tx+towerW+0.008, base, apexX, apexY)
	p.poly(shingleDark, tx+towerW+0.008, base, tx+towerW+dx+0.008, base+dy, apexX, apexY)
	p.line(tx+towerW*0.5, base, apexX, apexY, 0.003, shingleLight)
	// A gilt weathervane and ball.
	p.line(apexX, apexY, apexX, apexY-0.05, 0.005, gilt)
	p.circle(apexX, apexY-0.012, 0.008, gilt)
	p.line(apexX-0.014, apexY-0.036, apexX+0.014, apexY-0.036, 0.004, gilt)
}

// townHall: a two-storey rådhus in yellow ochre with white pilasters, a
// pediment over the door and a lantern with a clock on the roof.
func townHall(p pen) {
	const (
		w, d  = 0.4, 0.2
		wallH = storeyHeight * 2.1
	)
	x0 := -w / 2
	roof := [3]color.RGBA{roofTile, roofTileDark, roofTileLight}
	rx0, rx1, ry := gableBox(p, x0, w, wallH, d, 0.6, hallYellow, roof)
	top := -wallH

	// Pilasters at the corners and either side of the door.
	for _, x := range []float64{x0, x0 + w - 0.016, -0.05, 0.034} {
		p.rect(x, top, 0.016, wallH, townWhite)
	}
	p.line(x0, top+0.004, x0+w, top+0.004, 0.01, townWhite)
	p.line(x0, top+storeyHeight*1.05, x0+w, top+storeyHeight*1.05, 0.007, townWhite)
	// Windows on both storeys, and the door with steps in the middle.
	for _, cx := range []float64{-0.15, -0.09, 0.09, 0.15} {
		townWindow(p, cx, -storeyHeight*0.6)
		townWindow(p, cx, -storeyHeight*1.65)
	}
	townWindow(p, -0.008, -storeyHeight*1.65)
	p.rect(-0.03, -0.11, 0.044, 0.11, doorGreen)
	p.ellipse(-0.008, -0.11, 0.022, 0.015, doorGreen)
	p.line(-0.008, -0.1, -0.008, 0, 0.003, scale(doorGreen, 0.75))
	p.rect(-0.05, 0, 0.084, 0.01, graniteLight)
	p.rect(-0.058, 0.008, 0.1, 0.01, graniteMid)
	// Pediment over the middle bay.
	p.poly(townWhite, -0.07, top+0.006, 0.054, top+0.006, -0.008, top-0.06)
	p.poly(hallYellow, -0.052, top-0.002, 0.036, top-0.002, -0.008, top-0.045)
	p.circle(-0.008, top-0.02, 0.01, townWhite)

	// The lantern on the ridge: a white drum with a clock, a dark cap
	// and a gilt finial.
	lx := (rx0+rx1)/2 - 0.03
	lw := 0.06
	p.rect(lx-lw/2, ry-0.07, lw, 0.075, townWhite)
	p.rect(lx+lw/2, ry-0.07, 0.018, 0.075, churchShade)
	p.circle(lx, ry-0.035, 0.019, signBlack)
	p.circle(lx, ry-0.035, 0.015, townWhite)
	p.line(lx, ry-0.035, lx, ry-0.047, 0.003, signBlack)
	p.line(lx, ry-0.035, lx+0.008, ry-0.032, 0.003, signBlack)
	p.poly(shingle, lx-lw/2-0.008, ry-0.07, lx+lw/2+0.026, ry-0.07, lx+0.009, ry-0.13)
	p.line(lx+0.009, ry-0.13, lx+0.009, ry-0.165, 0.005, gilt)
	p.circle(lx+0.009, ry-0.145, 0.007, gilt)
}

// marketStall: a trestle table under a striped awning, with goods.
func marketStall(p pen, rng *rand.Rand) {
	dropShadow(p, 0.1)
	for _, x := range []float64{-0.055, 0.055} {
		p.line(x, 0, x, -0.11, 0.008, fenceWoodDk)
	}
	p.rect(-0.06, -0.05, 0.12, 0.012, fenceWood)
	p.rect(-0.055, -0.038, 0.11, 0.03, timber)
	goods := []color.Color{apple, ryeLight, appleLeaf, townWhite, stook}
	for i := range 5 {
		p.circle(-0.04+float64(i)*0.02, -0.058, 0.009, goods[rng.IntN(len(goods))])
	}
	for i := range 6 {
		clr := color.Color(awningRed)
		if i%2 == 1 {
			clr = townWhite
		}
		x := -0.068 + float64(i)*0.0227
		p.poly(clr, x, -0.105, x+0.0227, -0.105, x+0.0227+0.01, -0.14, x+0.01, -0.14)
	}
	p.line(-0.068, -0.105, 0.068, -0.105, 0.004, faluRedDark)
}

// smithy: a low forge of tarred timber with a big stone chimney, its wide
// door open on the glowing hearth, and an anvil on a stump outside.
func smithy(p pen, w float64, rng *rand.Rand) {
	const wallH, d = 0.12, 0.16
	x0 := -w / 2
	roof := [3]color.RGBA{roofBoard, roofBoardDark, roofBoardLight}
	_, rx1, ry := gableBox(p, x0, w, wallH, d, 0.55, timberLog, roof)
	for y := -wallH + 0.015; y < 0; y += 0.02 {
		p.line(x0, y, x0+w, y, 0.004, timberDark) // log courses
	}
	// The open door and the forge fire inside.
	dw := math.Min(0.09, w*0.4)
	p.rect(-dw/2, -0.095, dw, 0.095, forgeDark)
	p.ellipse(0, -0.03, dw*0.32, 0.022, forgeGlow)
	p.ellipse(0, -0.033, dw*0.16, 0.012, ryeLight)
	// A big chimney at the back of the ridge, smoking.
	cx := rx1 - 0.04
	p.rect(cx-0.022, ry-0.07, 0.044, 0.08, chimneyStone)
	p.rect(cx-0.027, ry-0.078, 0.054, 0.012, chimneyTop)
	for i := range 3 {
		r := 0.018 + float64(i)*0.008
		p.circle(cx+0.01+float64(i)*0.02+rng.Float64()*0.01, ry-0.1-float64(i)*0.035, r, smoke)
	}
	// Anvil on its stump, beside the door.
	ax := x0 + 0.035
	p.rect(ax-0.012, 0.0, 0.024, 0.03, trunk)
	p.poly(iron, ax-0.022, 0, ax+0.02, 0, ax+0.026, -0.012, ax-0.03, -0.012)
	p.rect(ax-0.006, 0.0, 0.012, 0.006, iron)
}

// drawSign hangs the shop's sign from a bracket at the house's left corner.
func (h townHouse) drawSign(p pen) {
	x0 := -h.w / 2
	y := -storeyHeight*0.92 - 0.016
	if h.shop == core.School {
		return
	}
	p.line(x0+0.006, y, x0-0.045, y, 0.006, iron)
	p.line(x0+0.006, y+0.02, x0-0.03, y, 0.004, iron)
	sx := x0 - 0.04
	switch h.shop {
	case core.Inn:
		p.rect(sx-0.024, y+0.006, 0.048, 0.042, signBlue)
		p.rect(sx-0.024, y+0.006, 0.048, 0.006, gilt)
		p.rect(sx-0.009, y+0.02, 0.016, 0.02, townWhite) // a tankard
		p.line(sx+0.007, y+0.025, sx+0.013, y+0.033, 0.004, townWhite)
	case core.Store:
		p.rect(sx-0.024, y+0.006, 0.048, 0.034, signGreen)
		p.rect(sx-0.02, y+0.017, 0.04, 0.005, gilt)
		p.rect(sx-0.02, y+0.027, 0.04, 0.005, gilt)
	case core.Bakery:
		// A gilt kringla, the baker's pretzel.
		p.ellipse(sx, y+0.03, 0.022, 0.018, gilt)
		p.ellipse(sx-0.008, y+0.026, 0.007, 0.006, h.wall)
		p.ellipse(sx+0.008, y+0.026, 0.007, 0.006, h.wall)
		p.ellipse(sx, y+0.04, 0.008, 0.004, h.wall)
	case core.Apothecary:
		p.rect(sx-0.022, y+0.006, 0.044, 0.04, signBlack)
		p.poly(gilt, sx-0.01, y+0.016, sx+0.01, y+0.016, sx+0.006, y+0.036, sx-0.006, y+0.036) // a mortar
	}
}

// drawShopExtras adds what stands outside a shop or sits on its roof.
func (h townHouse) drawShopExtras(p pen, ridgeX, ridgeY float64) {
	switch h.shop {
	case core.Store:
		// Barrels and a crate by the door.
		x := h.w/2 - 0.04
		p.rect(x-0.012, -0.03, 0.026, 0.03, timber)
		p.line(x-0.012, -0.02, x+0.014, -0.02, 0.003, iron)
		p.rect(x-0.042, -0.025, 0.026, 0.025, fenceWood)
	case core.School:
		// A small bell turret on the ridge.
		p.rect(ridgeX-0.016, ridgeY-0.05, 0.032, 0.05, townWhite)
		p.rect(ridgeX-0.009, ridgeY-0.04, 0.018, 0.022, forgeDark)
		p.circle(ridgeX, ridgeY-0.028, 0.007, gilt)
		p.poly(shingle, ridgeX-0.024, ridgeY-0.05, ridgeX+0.024, ridgeY-0.05, ridgeX, ridgeY-0.085)
	}
}
