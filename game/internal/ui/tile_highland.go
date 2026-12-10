package ui

import (
	"image/color"
	"math"
	"math/rand/v2"

	"github.com/lonnblad/the-village-weave/game/internal/core"
)

// Mountain: Swedish mountains are old, worn-down and rounded, nothing like
// the jagged Alps or Norway's fjord walls. A mountain tile is a gently
// rolling surface: heath at the foot, bare grey rock on the tops, spruces
// on the lower slopes.
//
// The surface is a heightfield drawn as small shaded triangles (a soft
// low-poly look). Neighboring mountains join into one continuous ridge or
// plateau: the ground stays raised across every edge shared with another
// mountain and only slopes down to the heath towards edges that face other
// land. Each tile adds a low, rounded summit of its own, a little higher the
// more mountain neighbors it has.

const (
	ridgeHeight  = 0.34 // height of the shared ridge, in hex radii
	ridgeFalloff = 0.8  // how far in from an open edge the slope reaches
	terrainSteps = 8    // subdivisions per sector of the hex

	// summitReach2 is the squared radius of a tile's own summit. With the
	// summit's offset from the center it still ends inside the hex, so it
	// never changes the height along a shared edge.
	summitReach2 = 0.55
)

// mountainShape is the heightfield of one mountain tile.
type mountainShape struct {
	same     [6]bool
	linked   bool    // has at least one mountain neighbor
	summit   float64 // height of the tile's own rounded summit
	summitX  float64 // the summit's offset from the center
	summitY  float64
	edgeDirs [6][2]float64
	// A homestead's level pad and yard: its center, and the pad's height.
	home         bool
	homeX, homeY float64
	padH         float64
	// marks are the roads and paths laid on the terrain.
	marks []groundMark
}

func newMountainShape(c tileCtx, rng *rand.Rand) mountainShape {
	n := float64(c.connections())
	m := mountainShape{same: c.same, linked: n > 0}
	if m.linked {
		m.summit = 0.1 + 0.035*n + rng.Float64()*0.1
	} else {
		m.summit = 0.5 + rng.Float64()*0.08
	}
	m.summitX = (rng.Float64()*2 - 1) * 0.08
	m.summitY = (rng.Float64()*2 - 1) * 0.06
	for d := range 6 {
		x, y := edgeDir(d)
		m.edgeDirs[d] = [2]float64{x, y}
	}
	if c.hasHome() {
		// The summit stands back from the homestead, and lower when it would
		// rise in front of it.
		ex, ey := c.homeDir()
		m.summitX, m.summitY = -ex*0.18, -ey*0.18
		if ey < 0 {
			m.summit *= 0.6
		}
		m.homeX, m.homeY = c.homeCenter()
		m.padH = m.height(m.homeX, m.homeY) * 0.7
		m.home = true
	}
	m.marks = c.wayMarks()
	return m
}

// padWeight is how much the ground at (x, y) is levelled for the
// homestead: fully on its yard, fading out around it.
func (m mountainShape) padWeight(x, y float64) float64 {
	if !m.home {
		return 0
	}
	return 1 - smoothstep((math.Hypot(x-m.homeX, y-m.homeY)-0.2)/0.18)
}

// height returns the terrain height at ground point (x, y), in hex radii.
//
// The ridge part depends only on the distance to the nearest edge that
// doesn't lead to another mountain. Two mountain tiles see mirror-image
// open edges near their shared edge (the third tile at each shared corner
// borders both), and edges further away are beyond the falloff, so both
// tiles compute the same height along the shared edge and join seamlessly.
// The summit fades to nothing before it reaches any edge.
func (m mountainShape) height(x, y float64) float64 {
	h := 0.0
	if m.linked {
		open := math.Inf(1)
		for d, e := range m.edgeDirs {
			if !m.same[d] {
				open = math.Min(open, sqrt3/2-(x*e[0]+y*e[1]))
			}
		}
		h = ridgeHeight * smoothstep(open/ridgeFalloff)
	}
	dx, dy := x-m.summitX, y-m.summitY
	if r2 := (dx*dx + dy*dy) / summitReach2; r2 < 1 {
		f := 1 - r2
		h += m.summit * f * f
	}
	if w := m.padWeight(x, y); w > 0 {
		h += (m.padH - h) * w
	}
	return h
}

func smoothstep(t float64) float64 {
	t = math.Max(0, math.Min(1, t))
	return t * t * (3 - 2*t)
}

func highlandGround(p pen, rng *rand.Rand, _ tileCtx) {
	meadowGround(p, rng, heath, mossLight, heathDark, 18)
	for _, pt := range scatter(rng, 14, 0.95) {
		p.ellipse(pt[0], pt[1], 0.03+rng.Float64()*0.03, 0.02+rng.Float64()*0.02, heather)
	}
}

// sunDir points towards the sun: from the upper left, high in the sky.
var sunDir = func() [3]float64 {
	x, y, z := normalize3(-0.55, -0.35, 0.75)
	return [3]float64{x, y, z}
}()

func highlandObjects(p pen, rng *rand.Rand, c tileCtx) []prop {
	m := newMountainShape(c, rng)
	var props []prop

	// lift returns the screen pen for ground point (x, y) raised onto the
	// terrain.
	lift := func(x, y float64) pen {
		q := p.at(x, y)
		q.oy -= m.height(x, y) * p.u
		return q
	}

	// The terrain: each sector of the hex split into small triangles, each
	// shaded by its slope and colored by its height.
	const k = terrainSteps
	for s := range 6 {
		ax, ay := cornerDir(s)
		bx, by := cornerDir((s + 1) % 6)
		vert := func(i, j int) [2]float64 {
			fi, fj := float64(i)/k, float64(j)/k
			return [2]float64{ax*fi + bx*fj, ay*fi + by*fj}
		}
		for i := 0; i < k; i++ {
			for j := 0; i+j < k; j++ {
				tris := [][3][2]float64{{vert(i, j), vert(i+1, j), vert(i, j+1)}}
				if i+j+2 <= k {
					tris = append(tris, [3][2]float64{vert(i+1, j), vert(i+1, j+1), vert(i, j+1)})
				}
				for _, t := range tris {
					tri := t
					jitter := rng.Float64()
					patch := rng.Float64() < 0.12
					cy := (tri[0][1] + tri[1][1] + tri[2][1]) / 3
					props = append(props, prop{cy - 0.001, func() { m.drawTriangle(p, tri, jitter, patch) }})
				}
			}
		}
	}

	// Spruces on the lower slopes, rock outcrops and lichen-grey boulders
	// higher up.
	for _, pt := range scatter(rng, 34, 0.86) {
		x, y := pt[0], pt[1]
		if c.homeClear(x, y, 0.04) || c.onWay(x, y, 0.06) || c.digClear(x, y) {
			continue
		}
		h := m.height(x, y)
		switch {
		case h < 0.2 && rng.Float64() < 0.75:
			th := 0.26 + rng.Float64()*0.12
			q := lift(x, y)
			props = append(props, prop{y, func() { spruce(q, th) }})
		case h > 0.3 && rng.Float64() < 0.35:
			r := rand.New(rand.NewPCG(rng.Uint64(), 0))
			size := 0.04 + rng.Float64()*0.03
			q := lift(x, y)
			props = append(props, prop{y, func() { boulder(q, size, false, r) }})
		}
	}
	props = append(props, homeProps(rng, c, core.Mountain, lift)...)
	if c.dug > 0 {
		// Stone cut on the side towards the mine that digs it.
		x, y := c.digSpot()
		qr := rand.New(rand.NewPCG(rng.Uint64(), 1))
		face, blocks := lift(x-0.04, y-0.04), lift(x+0.06, y+0.07)
		props = append(props, prop{y - 0.04, func() { quarryFace(face, qr) }}, prop{y + 0.07, func() { stoneBlocks(blocks) }})
	}
	return append(props, scree(p, c)...)
}

// drawTriangle fills one terrain triangle: heath low down, rock up high,
// lit by the sun, with a slight random variation so the surface reads as
// faceted stone and turf.
func (m mountainShape) drawTriangle(p pen, tri [3][2]float64, jitter float64, patch bool) {
	var pts [3][3]float64
	for i, v := range tri {
		pts[i] = [3]float64{v[0], v[1], m.height(v[0], v[1])}
	}
	// Surface normal (x right, y towards the viewer, z up).
	ux, uy, uz := pts[1][0]-pts[0][0], pts[1][1]-pts[0][1], pts[1][2]-pts[0][2]
	vx, vy, vz := pts[2][0]-pts[0][0], pts[2][1]-pts[0][1], pts[2][2]-pts[0][2]
	nx, ny, nz := normalize3(uy*vz-uz*vy, uz*vx-ux*vz, ux*vy-uy*vx)
	if nz < 0 {
		nx, ny, nz = -nx, -ny, -nz
	}
	light := nx*sunDir[0] + ny*sunDir[1] + nz*sunDir[2]
	shade := 0.68 + 0.42*math.Max(0, light) + (jitter-0.5)*0.06

	avg := (pts[0][2] + pts[1][2] + pts[2][2]) / 3
	rockiness := smoothstep((avg - 0.12) / 0.3)
	if patch {
		rockiness *= 0.45 // patches of heath and moss on the tops
	}
	base := mix(heath, rockMid, rockiness)
	if m.home {
		// The quarry's yard of trodden spoil.
		cx, cy := (tri[0][0]+tri[1][0]+tri[2][0])/3, (tri[0][1]+tri[1][1]+tri[2][1])/3
		w := 1 - smoothstep((math.Hypot((cx-m.homeX)*0.8, cy-m.homeY-0.02)-0.1)/0.1)
		base = mix(base, quarrySpoil, w*0.85)
	}
	clr := scale(base, shade)

	xy := make([]float64, 0, 6)
	for _, v := range pts {
		sx, sy := p.pt(v[0], v[1])
		xy = append(xy, float64(sx), float64(sy)-v[2]*p.u)
	}
	flat := pen{dst: p.dst, u: 1, sy: 1}
	flat.poly(clr, xy...)
	// A hairline of the same color closes antialiasing gaps between
	// triangles.
	flat.polyline(0.8, clr, append(xy, xy[0], xy[1])...)

	// Roads and paths, laid onto the terrain. Every triangle a mark
	// touches paints it again, so a triangle drawn later over part of a
	// mark (it lies in front) doesn't cut it.
	for _, mk := range m.marks {
		if distToTriangle(mk.x, mk.y, tri) > mk.r {
			continue
		}
		sx, sy := p.pt(mk.x, mk.y)
		h := m.height(mk.x, mk.y)
		flat.ellipse(float64(sx), float64(sy)-h*p.u, mk.r*p.u, mk.r*p.u*p.sy, mk.clr)
	}
}

// distToTriangle returns how far the point (x, y) is from the triangle, 0
// inside it.
func distToTriangle(x, y float64, tri [3][2]float64) float64 {
	sign := func(a, b [2]float64) float64 { return (b[0]-a[0])*(y-a[1]) - (b[1]-a[1])*(x-a[0]) }
	s0, s1, s2 := sign(tri[0], tri[1]), sign(tri[1], tri[2]), sign(tri[2], tri[0])
	if (s0 >= 0 && s1 >= 0 && s2 >= 0) || (s0 <= 0 && s1 <= 0 && s2 <= 0) {
		return 0
	}
	d := math.Inf(1)
	for i := range 3 {
		a, b := tri[i], tri[(i+1)%3]
		px, py := closestOnSegment(x, y, a[0], a[1], b[0], b[1])
		d = math.Min(d, math.Hypot(x-px, y-py))
	}
	return d
}

func normalize3(x, y, z float64) (float64, float64, float64) {
	l := math.Sqrt(x*x + y*y + z*z)
	return x / l, y / l, z / l
}

func mix(a, b color.RGBA, t float64) color.RGBA {
	l := func(x, y uint8) uint8 { return uint8(float64(x) + (float64(y)-float64(x))*t) }
	return color.RGBA{l(a.R, b.R), l(a.G, b.G), l(a.B, b.B), 0xff}
}

func scale(c color.RGBA, f float64) color.RGBA {
	s := func(x uint8) uint8 { return uint8(math.Min(255, float64(x)*f)) }
	return color.RGBA{s(c.R), s(c.G), s(c.B), 0xff}
}

// digSpot is where a mine cuts stone on a mountain it works: part way
// towards the mine.
func (c tileCtx) digSpot() (x, y float64) {
	ex, ey := edgeDir(c.dug - 1)
	return ex * 0.42, ey * 0.42
}

// digClear reports whether (x, y) is kept clear for the stone cut there.
func (c tileCtx) digClear(x, y float64) bool {
	if c.dug == 0 {
		return false
	}
	dx, dy := c.digSpot()
	return math.Hypot(x-dx, y-dy) < 0.2
}
