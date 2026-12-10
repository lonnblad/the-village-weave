package ui

import (
	"cmp"
	"image/color"
	"maps"
	"math"
	"math/rand/v2"
	"slices"
	"time"

	"github.com/hajimehoshi/ebiten/v2"

	"github.com/lonnblad/the-village-weave/game/internal/core"
)

// Tiles are small dioramas: a top face of ground (grass, fields, moss) with
// standing objects on it, and visible soil or granite sides below. Each tile
// is rendered once into an offscreen image and then reused every frame.

const (
	tileSquash    = 0.75 // vertical squash of the top face (three-quarter view)
	tileDepth     = 0.17 // side height, in hex radii
	tileHeadroom  = 1.65 // room above the top face for trees, roofs and peaks, in hex radii
	tileImagePadd = 18
)

// tileArt is a rendered tile and where its top-face center lies in its
// images. The tile is split in two layers so a board can be drawn in two
// passes: every tile's base (shadow, sides, ground) first, then every
// tile's props back to front. That way a tile's ground never covers the
// trees, roofs or mountain flanks of the tile behind it.
type tileArt struct {
	base   *ebiten.Image
	props  *ebiten.Image
	cx, cy float64
	used   int // the last frame it was drawn in
}

type tileKey struct {
	t     core.TileType
	seed  uint64
	links tileLinks
	lod   lod // how much detail the art has
}

// lod is a level of detail. Zoomed out, a stepped renderer first leaves
// out the fine line-work (roof tiles, furrows, branches), then draws the
// board as a map (see tile_map.go).
type lod uint8

const (
	lodDetail lod = iota // everything
	lodSimple            // houses whole, but no fine line-work
	lodMap               // the map view
)

// simpleBelow is the zoom below which the board is drawn without fine
// line-work; below mapBelow it becomes a map.
const simpleBelow = 0.6

// homesAndWorkshops returns the homesteads and the workshops on worked
// land together: a windmill or kiln on a croft's land is drawn like a
// homestead of its own, facing its croft.
func homesAndWorkshops(b *core.Board) map[core.Hex]core.Homestead {
	homes, shops := b.Homesteads(), b.Workshops()
	if len(shops) == 0 {
		return homes
	}
	out := maps.Clone(homes)
	maps.Copy(out, shops)
	return out
}

// workAt returns the homestead or workshop at h, if there is one.
func workAt(b *core.Board, h core.Hex) (core.Homestead, bool) {
	if home, ok := b.Homesteads()[h]; ok {
		return home, true
	}
	shop, ok := b.Workshops()[h]
	return shop, ok
}

// tileLinks describes how a tile connects to its neighbors. Directions are
// core.East, core.NorthEast, ...
type tileLinks struct {
	// same[d] is true when the neighbor in direction d has the same type,
	// so the art should flow across that edge.
	same [6]bool
	// town is true for a city that has grown into a town, and townNear[d]
	// when the neighbor in direction d is such a town.
	town     bool
	townNear [6]bool
	// near[d] is the type of the neighbor in direction d, or 0 for water.
	near [6]core.TileType
	// site is what a town centre holds: its church or town hall, and shops.
	site core.TownSite
	// home is the homestead on a farm, forest or mountain tile.
	home core.Homestead
	// way says which edges a main road or a homestead path crosses.
	way core.Way
	// rot is how far the board is turned (see hexLayout): the other
	// fields are as seen on screen, turned with it.
	rot int
	// wall says which edges a dry-stone wall runs along: round the land
	// one homestead works, on one side of each edge only; wallNear when the
	// neighbor builds one along the shared edge on its side.
	wall, wallNear [6]bool
	// canal[d] is true on a tile with a canal through it, for each edge the
	// canal runs out to: towards water, or a canal running on. Land laid
	// across one of its ends turns it to other water (see Board.Place);
	// with none left by, it stops short in the tile, a stone-lined inlet
	// off the water at its other end.
	canal [6]bool
	// shops[d] is true on a croft when the neighbor in direction d is a
	// windmill or kiln it works: a path leads there from its yard.
	shops [6]bool
	// rampart is what a city tile's settlement has round it (see
	// tile_walls.go); waterGate[d] on a canal tile is the rampart whose
	// water gate spans the canal where it leaves a harbour in direction d.
	rampart   core.Rampart
	waterGate [6]core.Rampart
	// dug is 1 + the direction of the mine that digs stone on this
	// mountain, or 0.
	dug int
}

// boardFacts is what the tiles need to know about the whole board, worked
// out once per frame.
type boardFacts struct {
	sites  map[core.Hex]core.TownSite
	homes  map[core.Hex]core.Homestead
	ways   map[core.Hex]core.Way
	worked map[core.Hex]core.Hex
	shops  map[core.Hex]core.Homestead
}

func factsFor(b *core.Board) boardFacts {
	return boardFacts{sites: b.TownSites(), homes: homesAndWorkshops(b), ways: b.Ways(), worked: b.WorkedBy(), shops: b.Workshops()}
}

// linksFor returns how the tile at h connects to its neighbors on b. f is
// factsFor(b).
func linksFor(b *core.Board, f boardFacts, h core.Hex) tileLinks {
	l := tileLinks{same: b.SameNeighbors(h), town: b.IsTown(h), site: f.sites[h], home: f.homes[h], way: f.ways[h]}
	t, _ := b.At(h)
	for d, n := range h.Neighbors() {
		l.townNear[d] = b.IsTown(n)
		l.near[d], _ = b.At(n)
		l.wall[d] = f.walled(t, l.near[d], h, n, d)
		l.wallNear[d] = f.walled(l.near[d], t, n, h, (d+3)%6)
		if way, ok := b.Canal(h); ok && (d == way.In || d == way.Out) {
			l.canal[d] = l.near[d] == 0
			if nw, ok := b.Canal(n); ok && (nw.In == (d+3)%6 || nw.Out == (d+3)%6) {
				l.canal[d] = true
			}
		}
		if _, shop := f.shops[n]; shop && f.worked[n] == h {
			l.shops[d] = true
		}
	}
	if t == core.City {
		l.rampart = b.RampartAt(h)
	}
	if by, ok := f.worked[h]; ok && by != h && t == core.Mountain {
		for d, n := range h.Neighbors() {
			if n == by {
				l.dug = d + 1
			}
		}
	}
	nb := h.Neighbors()
	for d := range 6 {
		if !l.canal[d] || l.near[d] != 0 || !b.IsHarbourWater(nb[d]) {
			continue
		}
		for _, x := range nb[d].Neighbors() { // the town round the harbour
			l.waterGate[d] = max(l.waterGate[d], b.RampartAt(x))
		}
	}
	return l
}

// rotated returns the links as seen with the board turned k sixths of a
// turn counter-clockwise: what lies in direction d lies in d+k on screen.
func (l tileLinks) rotated(k int) tileLinks {
	k = ((k % 6) + 6) % 6
	if k == 0 {
		return l
	}
	out := l
	out.rot = k
	for d := range 6 {
		e := (d + k) % 6
		out.same[e], out.townNear[e], out.near[e] = l.same[d], l.townNear[d], l.near[d]
		out.wall[e], out.wallNear[e] = l.wall[d], l.wallNear[d]
		out.shops[e] = l.shops[d]
		out.canal[e] = l.canal[d]
		out.waterGate[e] = l.waterGate[d]
		out.way.Road[e], out.way.Path[e] = l.way.Road[d], l.way.Path[d]
	}
	out.home.Dir = (l.home.Dir + k) % 6
	if l.dug > 0 {
		out.dug = (l.dug-1+k)%6 + 1
	}
	return out
}

// walled reports whether the tile at h, of type t, builds a wall along its
// edge d towards n (of type nt): round the land each homestead works (not
// on mountains). Where two homesteads' land meets, the wall goes on one
// side only; next to a quarry's mountain, on this side.
func (f boardFacts) walled(t, nt core.TileType, h, n core.Hex, d int) bool {
	by, worked := f.worked[h]
	if !worked || t == core.Mountain {
		return false
	}
	nby, nWorked := f.worked[n]
	switch {
	case !nWorked || nt == core.Mountain:
		return true
	case nby == by:
		return false
	}
	return d < 3
}

// tileCtx tells the art about a tile's surroundings.
type tileCtx struct {
	tileLinks
	// wx, wy is the tile's center in board-wide tile units, for patterns
	// that must line up across tiles (such as field strips).
	wx, wy float64
}

func newTileCtx(h core.Hex, links tileLinks) tileCtx {
	h = rotateHex(h, links.rot) // where it shows, for patterns across tiles
	return tileCtx{
		tileLinks: links,
		wx:        sqrt3 * (float64(h.Q) + float64(h.R)/2),
		wy:        1.5 * float64(h.R),
	}
}

func (c tileCtx) connections() int {
	n := 0
	for _, s := range c.same {
		if s {
			n++
		}
	}
	return n
}

// tileRenderer draws tiles from cached images. A tile is rendered at the
// size it appears on screen, so it stays sharp at every zoom: when the zoom
// changes, tiles are rendered again at the new size, a few per frame, and
// until a tile's turn comes its nearest cached size is scaled to fit.
// Sizes and tiles that haven't been drawn for a while are dropped; tiles
// at the size in use are kept longer, so panning back to them is free.
type tileRenderer struct {
	r        float64 // tile radius at scale 1, in pixels
	sizes    map[float64]map[tileKey]*tileArt
	frame    int
	start    time.Time // when the current frame began
	rendered int       // tiles rendered this frame
	current  float64   // the size tiles were last asked for
	// stepped renders at a few sizes only (see renderSize), so zooming
	// re-renders tiles less often. It also draws a map when zoomed out
	// and leaves out detail when zoomed out (see lodFor): lod is the level
	// it last drew at, and fadeLeft the frames left of fading from fadeFrom.
	stepped  bool
	lod      lod
	fadeFrom lod
	fadeLeft int
}

const (
	// renderBudget is how long a frame may spend rendering tiles. A tile
	// with no image at all gets one each frame even past it; others show
	// another size, or a plain stand-in, until their turn.
	renderBudget = 8 * time.Millisecond
	// maxRendersPerFrame caps how many tile images are rendered in one
	// frame: a loaded game shows hundreds of tiles at once, and rendering
	// them all in its first frame takes gigabytes of GPU memory.
	maxRendersPerFrame = 8
	// fadeFrames is how long the board fades between map and detail.
	fadeFrames = 15
	// keepFrames is how long an unused tile image is kept, and
	// keepCurrentFrames how long one at the size in use is.
	keepFrames        = 10 * 60
	keepCurrentFrames = 60 * 60
	// sizeStep is how much bigger each size a stepped renderer renders at
	// is than the one below it, and stepAnchor (times the display scale)
	// one of those sizes: the board's starting zoom, so it starts crisp.
	sizeStep   = 1.4
	stepAnchor = startZoom
	// maxTileRadius caps the rendered tile size, to bound memory on very
	// large screens; beyond it tiles are scaled up.
	maxTileRadius = 300
)

func newTileRenderer(r float64) *tileRenderer {
	return &tileRenderer{r: r, sizes: map[float64]map[tileKey]*tileArt{}}
}

// newSteppedTileRenderer returns a renderer for a view that zooms: it
// renders at a few sizes and scales them down to fit.
func newSteppedTileRenderer(r float64) *tileRenderer {
	tr := newTileRenderer(r)
	tr.stepped = true
	return tr
}

// newFrame starts a frame: it resets the render budget and drops images
// that haven't been drawn for a while. Call it once per Draw.
func (tr *tileRenderer) newFrame() {
	tr.frame++
	tr.start = time.Now()
	tr.rendered = 0
	if tr.fadeLeft > 0 {
		tr.fadeLeft--
	}
	for res, arts := range tr.sizes {
		for k, a := range arts {
			keep := keepFrames
			if res == tr.current {
				keep = keepCurrentFrames
			}
			if tr.frame-a.used > keep {
				a.base.Deallocate()
				a.props.Deallocate()
				delete(arts, k)
			}
		}
		if len(arts) == 0 {
			delete(tr.sizes, res)
		}
	}
}

// seedFor gives each board position its own stable variation.
func seedFor(h core.Hex) uint64 {
	return uint64(int64(h.Q))*0x9E3779B97F4A7C15 ^ uint64(int64(h.R))*0xC2B2AE3D27D4EB4F
}

// tileLayer selects which part of a tile to draw.
type tileLayer int

const (
	layerBase  tileLayer = iota // shadow, sides and ground
	layerProps                  // standing objects
)

// draw draws one layer of the tile of type t at h, with its top-face center
// at (cx, cy), scaled by scale and faded to alpha. links tells how it
// connects to its neighbors. To draw several tiles,
// draw all their base layers first, then all their prop layers. A tile
// with no image yet, when this frame's renders are used up, is drawn in a
// later frame.
func (tr *tileRenderer) draw(dst *ebiten.Image, layer tileLayer, t core.TileType, h core.Hex, links tileLinks, cx, cy, scale, alpha float64) {
	l := tr.lodFor(scale)
	if l != tr.lod {
		// Zoomed across a level: fade from the one look to the other.
		tr.fadeFrom, tr.lod, tr.fadeLeft = tr.lod, l, fadeFrames
	}
	if tr.fadeLeft > 0 {
		k := 1 - float64(tr.fadeLeft)/fadeFrames
		tr.drawArt(dst, layer, t, h, links, cx, cy, scale, alpha, tr.fadeFrom)
		tr.drawArt(dst, layer, t, h, links, cx, cy, scale, alpha*k, l)
		return
	}
	tr.drawArt(dst, layer, t, h, links, cx, cy, scale, alpha, l)
}

// drawArt draws one layer of a tile at level of detail l.
func (tr *tileRenderer) drawArt(dst *ebiten.Image, layer tileLayer, t core.TileType, h core.Hex, links tileLinks, cx, cy, scale, alpha float64, l lod) {
	art, res := tr.get(t, h, links, scale, l)
	if art == nil {
		return
	}
	op := &ebiten.DrawImageOptions{}
	op.ColorScale.ScaleAlpha(float32(alpha))
	if k := scale / res; math.Abs(k-1) > 1e-9 {
		op.GeoM.Translate(-art.cx, -art.cy)
		op.GeoM.Scale(k, k)
		op.GeoM.Translate(cx, cy)
		op.Filter = ebiten.FilterLinear
	} else {
		// Drawn at its own size: snap to whole pixels so it stays crisp.
		op.GeoM.Translate(math.Round(cx-art.cx), math.Round(cy-art.cy))
	}
	img := art.base
	if layer == layerProps {
		img = art.props
	}
	dst.DrawImage(img, op)
}

// drawWhole draws a single, standalone tile (both layers).
func (tr *tileRenderer) drawWhole(dst *ebiten.Image, t core.TileType, h core.Hex, cx, cy, scale float64) {
	tr.draw(dst, layerBase, t, h, tileLinks{}, cx, cy, scale, 1)
	tr.draw(dst, layerProps, t, h, tileLinks{}, cx, cy, scale, 1)
}

// get returns the tile's art for drawing at scale at level of detail l,
// and the scale it was rendered at. When this frame's render budget is
// spent it makes do with art at another size or level, and failing that
// returns nil: the tile shows up in a later frame.
func (tr *tileRenderer) get(t core.TileType, h core.Hex, links tileLinks, scale float64, l lod) (*tileArt, float64) {
	k := tileKey{t: t, seed: seedFor(h), links: links, lod: l}
	want := tr.renderSize(scale)
	tr.current = want
	if a, ok := tr.sizes[want][k]; ok {
		a.used = tr.frame
		return a, want
	}
	if tr.canRender(l, false) {
		return tr.renderAt(k, h, want), want
	}
	if a, res := tr.closest(k, want); a != nil {
		return a, res
	}
	if tr.canRender(l, true) {
		return tr.renderAt(k, h, want), want
	}
	return nil, 0
}

// closest finds the art for the tile with key k nearest in size to want:
// at its own level of detail if there is any, else at another one.
func (tr *tileRenderer) closest(k tileKey, want float64) (*tileArt, float64) {
	levels := []lod{k.lod, lodDetail + lodSimple - k.lod, lodMap}
	if k.lod == lodMap {
		levels = []lod{lodMap, lodSimple, lodDetail}
	}
	for _, l := range levels {
		k.lod = l
		best, bestRes := (*tileArt)(nil), 0.0
		for res, arts := range tr.sizes {
			a, ok := arts[k]
			if ok && (best == nil || math.Abs(math.Log(res/want)) < math.Abs(math.Log(bestRes/want))) {
				best, bestRes = a, res
			}
		}
		if best != nil {
			best.used = tr.frame
			return best, bestRes
		}
	}
	return nil, 0
}

// renderSize returns the size to render a tile drawn at scale at: the
// scale itself, or for a stepped renderer the smallest step at least as
// big, so the image is only ever scaled down. Capped at maxTileRadius.
func (tr *tileRenderer) renderSize(scale float64) float64 {
	if tr.stepped {
		anchor := stepAnchor * disp.s
		k := math.Ceil(math.Log(scale/anchor)/math.Log(sizeStep) - 1e-9)
		scale = anchor * math.Pow(sizeStep, k)
	}
	return math.Min(scale, maxTileRadius/tr.r)
}

// canRender reports whether this frame may render another tile at level
// l: within the budget, or past it the first one for a tile with no image
// at all (fresh), so tiles keep coming in even when each takes long. Only
// the board's (stepped) renderer keeps to a budget: cards and the menu
// show a handful of tiles, and always render them. Map art is quick, so
// only time limits how many of those a frame renders.
func (tr *tileRenderer) canRender(l lod, fresh bool) bool {
	if !tr.stepped {
		return true
	}
	if l != lodMap && tr.rendered >= maxRendersPerFrame {
		return false
	}
	return time.Since(tr.start) < renderBudget || (fresh && tr.rendered == 0)
}

// prefetch renders a tile near the screen ahead of time, if the frame
// has budget left. It reports whether there may be budget for more.
func (tr *tileRenderer) prefetch(t core.TileType, h core.Hex, links tileLinks, scale float64) bool {
	l := tr.lodFor(scale)
	k := tileKey{t: t, seed: seedFor(h), links: links, lod: l}
	want := tr.renderSize(scale)
	if a, ok := tr.sizes[want][k]; ok {
		a.used = tr.frame
		return true
	}
	if !tr.canRender(l, false) {
		return false
	}
	tr.renderAt(k, h, want)
	return true
}

// renderAt renders the tile with key k at size want, and keeps it.
func (tr *tileRenderer) renderAt(k tileKey, h core.Hex, want float64) *tileArt {
	tr.rendered++
	tileRenders++
	t0 := time.Now()
	ctx := newTileCtx(h, k.links)
	// Render at twice the size without anti-aliasing, then scale down: it
	// looks the same and costs a quarter (see vectorAA). Drawing from the
	// big images also makes Ebitengine fill the queued shapes now, inside
	// the render budget, rather than when the board draws the tile.
	vectorAA = false
	var big *tileArt
	if k.lod == lodMap {
		big = tr.renderMap(k.t, k.seed, ctx, want*supersample)
	} else {
		big = tr.render(k.t, k.seed, ctx, want*supersample, k.lod == lodSimple)
	}
	vectorAA = true
	a := &tileArt{base: shrink(big.base, supersample), props: shrink(big.props, supersample), cx: big.cx / supersample, cy: big.cy / supersample}
	big.base.Deallocate()
	big.props.Deallocate()
	tileRenderTime += time.Since(t0)
	tr.store(k, want, a)
	return a
}

// supersample is how many times bigger tiles are rendered than shown.
const supersample = 2

// shrink returns img scaled down by k, smoothly.
func shrink(img *ebiten.Image, k float64) *ebiten.Image {
	b := img.Bounds()
	out := ebiten.NewImage(int(math.Ceil(float64(b.Dx())/k)), int(math.Ceil(float64(b.Dy())/k)))
	op := &ebiten.DrawImageOptions{Filter: ebiten.FilterLinear}
	op.GeoM.Scale(1/k, 1/k)
	out.DrawImage(img, op)
	return out
}

// lodFor returns the level of detail tiles drawn at scale are drawn at.
// Only a stepped renderer (the board) leaves out detail.
func (tr *tileRenderer) lodFor(scale float64) lod {
	switch {
	case !tr.stepped:
		return lodDetail
	case scale < mapBelow*disp.s:
		return lodMap
	case scale < simpleBelow*disp.s:
		return lodSimple
	}
	return lodDetail
}

func (tr *tileRenderer) store(k tileKey, want float64, a *tileArt) {
	a.used = tr.frame
	if tr.sizes[want] == nil {
		tr.sizes[want] = map[tileKey]*tileArt{}
	}
	tr.sizes[want][k] = a
}

// plainGround is the colour a tile's ground mostly has.
func plainGround(t core.TileType) color.Color {
	switch t {
	case core.Forest:
		return moss
	case core.Grain:
		return rye
	case core.Mountain:
		return heath
	}
	return meadow
}

// tileStyle describes how to paint one tile type.
type tileStyle struct {
	sides   [3]color.Color // left-facing, front-facing, right-facing side colors
	ground  func(p pen, rng *rand.Rand, c tileCtx)
	objects func(p pen, rng *rand.Rand, c tileCtx) []prop
}

func styleFor(t core.TileType) tileStyle {
	soil := [3]color.Color{soilLight, soilMid, soilDark}
	switch t {
	case core.Forest:
		return tileStyle{soil, forestGround, forestObjects}
	case core.Grain:
		return tileStyle{soil, grainGround, grainObjects}
	case core.Mountain:
		return tileStyle{[3]color.Color{graniteLight, graniteMid, graniteDark}, highlandGround, highlandObjects}
	case core.City:
		return tileStyle{soil, cityGround, cityObjects}
	}
	return tileStyle{soil, func(p pen, _ *rand.Rand, _ tileCtx) { p.rect(-1.2, -1.2, 2.4, 2.4, meadow) }, nil}
}

// render draws a tile at res times the renderer's size. Pixel-sized details
// (rims, the seam overlap, the shadow offset) scale along, so the tile
// looks the same at every size. simple leaves out the fine line-work.
func (tr *tileRenderer) render(t core.TileType, seed uint64, ctx tileCtx, res float64, simple bool) *tileArt {
	r := tr.r * res
	sy := tileSquash
	depth := tileDepth * r
	pad := int(math.Ceil(tileImagePadd * res))
	w := int(2*r) + 2*pad
	h := int(tileHeadroom*r+2*r*sy+depth) + 2*pad
	cx := float64(w) / 2
	cy := float64(pad) + tileHeadroom*r + r*sy

	style := styleFor(t)
	img := ebiten.NewImage(w, h)

	// Soft shadow on the water, then the sides.
	drawShadow(img, cx, cy, r, sy, depth, res)
	drawShallows(img, ctx, t, cx, cy, r, sy, depth, res)
	drawSides(img, ctx, t, rand.New(rand.NewPCG(seed, 5)), cx, cy, r, sy, depth, res, style.sides)

	// Ground, clipped to the top face: paint it on its own image, then keep
	// only what falls inside the hex.
	ground := ebiten.NewImage(w, h)
	gp := pen{dst: ground, ox: cx, oy: cy, u: r, sy: sy, simple: simple}
	style.ground(gp, rand.New(rand.NewPCG(seed, 1)), ctx)
	seamGround(gp, rand.New(rand.NewPCG(seed, 3)), ctx, t)
	shoreGround(gp, rand.New(rand.NewPCG(seed, 6)), ctx, t)
	canalGround(gp, ctx, t)
	wayGround(gp, rand.New(rand.NewPCG(seed, 4)), ctx, t) // over a canal: a bridge
	if t == core.City && !ctx.town && ctx.hasCanal() {
		canalFootbridges(gp, ctx, villageRoads(ctx))
	}
	top := ebiten.NewImage(w, h)
	// The mask is a hair larger than the hex so neighboring tiles overlap
	// and no water shows through the seam.
	fillPath(top, hexTopPath(cx, cy, r+0.8*res, sy), color.White)
	top.DrawImage(ground, &ebiten.DrawImageOptions{Blend: ebiten.BlendSourceIn})
	img.DrawImage(top, nil)
	ground.Deallocate()
	top.Deallocate()

	// Rim: a dark outline, with a light edge along the sunny upper-left
	// sides, only where the tile faces the water. Edges shared with other
	// land get no rim, so the tiles read as one piece of land (see
	// seamGround).
	rim := pen{dst: img, u: 1, sy: 1}
	for d := range 6 {
		if ctx.near[d] != 0 || shoreOf(t) == shoreBeach {
			continue // a beach runs into the water with no edge
		}
		a, b := edgeCorners(d)
		ax, ay := corner(cx, cy, r, sy, a)
		bx, by := corner(cx, cy, r, sy, b)
		lx, ly := corner(cx, cy, r-1.5*res, sy, a)
		mx, my := corner(cx, cy, r-1.5*res, sy, b)
		// Broken where a canal runs out across the edge.
		spans := [][2]float64{{0, 1}}
		if ctx.canal[d] {
			spans = [][2]float64{{0, 0.5 - canalStoneW/2}, {0.5 + canalStoneW/2, 1}}
		}
		for _, s := range spans {
			lerp := func(x0, y0, x1, y1, t float64) (float64, float64) { return x0 + (x1-x0)*t, y0 + (y1-y0)*t }
			x0, y0 := lerp(ax, ay, bx, by, s[0])
			x1, y1 := lerp(ax, ay, bx, by, s[1])
			rim.line(x0, y0, x1, y1, 2*res, rimDark)
			if d == core.West || d == core.NorthWest || d == core.NorthEast {
				x0, y0 = lerp(lx, ly, mx, my, s[0])
				x1, y1 = lerp(lx, ly, mx, my, s[1])
				rim.line(x0, y0, x1, y1, 1.5*res, rimLight)
			}
		}
	}

	// Standing objects, back to front, on their own layer.
	propsImg := ebiten.NewImage(w, h)
	pp := pen{dst: propsImg, ox: cx, oy: cy, u: r, sy: sy, simple: simple}
	var props []prop
	if style.objects != nil {
		props = style.objects(pp, rand.New(rand.NewPCG(seed, 2)), ctx)
	}
	props = append(props, rampartProps(pp, ctx)...)
	if len(props) > 0 {
		slices.SortStableFunc(props, func(a, b prop) int { return cmp.Compare(a.y, b.y) })
		for _, pr := range props {
			pr.draw()
		}
	}
	return &tileArt{base: img, props: propsImg, cx: cx, cy: cy}
}

// prop is a standing object, drawn in order of its ground y (back to front).
type prop struct {
	y    float64
	draw func()
}

func drawShadow(dst *ebiten.Image, cx, cy, r, sy, depth, res float64) {
	fillPath(dst, hexTopPath(cx+4*res, cy+depth+5*res, r, sy), tileShade)
}

// drawSides draws the visible side faces below the top face's four lower
// edges, with a darker band at the top (turf) and a soil stratum line; a
// face towards the water shows the tile's shore (see shoreSide).
func drawSides(dst *ebiten.Image, c tileCtx, t core.TileType, rng *rand.Rand, cx, cy, r, sy, depth, res float64, sides [3]color.Color) {
	p := pen{dst: dst, u: 1, sy: 1}
	faces := []struct {
		from int
		clr  color.Color
	}{
		{0, sides[2]}, // right edge (vertical)
		{1, sides[1]}, // lower right
		{2, sides[0]}, // lower left
		{3, sides[0]}, // left edge (vertical)
	}
	for i, f := range faces {
		ax, ay := corner(cx, cy, r, sy, f.from)
		bx, by := corner(cx, cy, r, sy, f.from+1)
		if c.facesWater(faceDir(f.from)) {
			var mouth func(xy ...float64)
			if c.canal[faceDir(f.from)] {
				mouth = func(xy ...float64) {
					g := pen{dst: dst, ox: cx, oy: cy, u: r, sy: sy}
					canalCut(g, c, t, func(m pen) { pen{dst: m.dst, u: 1, sy: 1}.poly(color.White, xy...) })
				}
			}
			shoreSide(p, rng, shoreOf(t), [4]int{2, 1, 0, 0}[i], ax, ay, bx, by, depth,
				c.cornerBank(t, f.from), c.cornerBank(t, f.from+1), res, mouth)
			continue
		}
		p.poly(f.clr, ax, ay, bx, by, bx, by+depth, ax, ay+depth)
		p.poly(soilStratum, ax, ay+depth*0.55, bx, by+depth*0.55, bx, by+depth*0.62, ax, ay+depth*0.62)
		p.poly(rimDark, ax, ay, bx, by, bx, by+depth*0.18, ax, ay+depth*0.18)
	}
}

// scatter returns up to n random points inside the hex of radius maxR
// (unsquashed tile units).
func scatter(rng *rand.Rand, n int, maxR float64) [][2]float64 {
	out := make([][2]float64, 0, n)
	for len(out) < n {
		x, y := rng.Float64()*2-1, rng.Float64()*2-1
		if insideHex(x, y, maxR) {
			out = append(out, [2]float64{x, y})
		}
	}
	return out
}

// jitterGrid returns roughly evenly spaced points inside the hex of radius
// maxR, each nudged randomly, for natural-looking groves and clusters.
func jitterGrid(rng *rand.Rand, step, jitter, maxR float64) [][2]float64 {
	var out [][2]float64
	row := 0
	for y := -1.0; y <= 1.0; y += step * 0.85 {
		off := 0.0
		if row%2 == 1 {
			off = step / 2
		}
		row++
		for x := -1.0 + off; x <= 1.0; x += step {
			px := x + (rng.Float64()*2-1)*jitter
			py := y + (rng.Float64()*2-1)*jitter
			if insideHex(px, py, maxR) {
				out = append(out, [2]float64{px, py})
			}
		}
	}
	return out
}

// meadowGround paints a grassy surface with soft patches and grass tufts.
func meadowGround(p pen, rng *rand.Rand, base color.Color, light, dark color.Color, tufts int) {
	p.rect(-1.2, -1.2, 2.4, 2.4, base)
	for _, pt := range scatter(rng, 18, 1.1) {
		c := light
		if rng.IntN(2) == 0 {
			c = dark
		}
		p.ellipse(pt[0], pt[1], 0.08+rng.Float64()*0.14, 0.06+rng.Float64()*0.1, c)
	}
	for _, pt := range scatter(rng, tufts, 0.95) {
		grassTuft(p.at(pt[0], pt[1]).scaled(0.6), grassBlade)
	}
}

func grassTuft(p pen, clr color.Color) {
	p.line(0, 0, -0.03, -0.05, 0.008, clr)
	p.line(0, 0, 0, -0.06, 0.008, clr)
	p.line(0, 0, 0.03, -0.045, 0.008, clr)
}

// edgeCorners returns the corner indices (see corner) at the ends of the
// edge facing direction d.
func edgeCorners(d int) (a, b int) {
	return (6 - d) % 6, (7 - d) % 6
}

// edgeDir returns the unit vector (tile units, y down) from the center
// towards the middle of the edge facing direction d.
func edgeDir(d int) (x, y float64) {
	a := -math.Pi / 3 * float64(d)
	return math.Cos(a), math.Sin(a)
}

// cornerDir returns the unit vector towards corner i.
func cornerDir(i int) (x, y float64) {
	return corner(0, 0, 1, 1, i)
}

// hexNorm returns how far (x, y) is from the center as a fraction of the
// distance to the nearest edge in that direction (1 means on the edge), and
// which edge (direction) that is.
func hexNorm(x, y float64) (norm float64, dir int) {
	for d := range 6 {
		ex, ey := edgeDir(d)
		if n := (x*ex + y*ey) / (sqrt3 / 2); n > norm || d == 0 {
			norm, dir = n, d
		}
	}
	return norm, dir
}

// edgeBand paints a strip along the inside of edge d, from the edge in to
// the fraction inner of the way to the center.
func edgeBand(p pen, d int, inner float64, clr color.Color) {
	a, b := edgeCorners(d)
	ax, ay := cornerDir(a)
	bx, by := cornerDir(b)
	const out = 1.08 // past the edge; the mask trims it
	p.poly(clr, ax*out, ay*out, bx*out, by*out, bx*inner, by*inner, ax*inner, ay*inner)
}

// alongEdge returns the point a fraction t along edge d, pulled in to the
// fraction inset of the way from the center.
func alongEdge(d int, t, inset float64) (x, y float64) {
	a, b := edgeCorners(d)
	ax, ay := cornerDir(a)
	bx, by := cornerDir(b)
	return (ax + (bx-ax)*t) * inset, (ay + (by-ay)*t) * inset
}
