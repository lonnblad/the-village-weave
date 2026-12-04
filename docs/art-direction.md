# Art direction

A cozy, sunny take on rural **Småland in the 1600s–1700s**, presented as small
**2D diorama tiles** floating on a calm lake. Detail level and chunky tile
look are inspired by Fangtopia, without its spooky/Halloween mood: daytime,
warm and earthy.

## Look

- **Tiles**: pointy-top hexes seen from a three-quarter angle (top face
  squashed to 75 %), with visible soil or granite sides and a soft shadow on
  the water. Light comes from the upper left.
- **Detail**: each tile carries many small hand-placed or scattered props
  (trees, stones, stooks, fences, flowers) drawn as flat vector shapes with
  a light and a shaded side. No outlines on props; tiles get a thin rim
  only where they face the water.
- **Variation**: props are placed from a seed per board position, so the
  same tile type looks a little different in different places.

## Connecting tiles

Tiles of the same type that sit next to each other should read as one
piece of land. Each tile's art knows which of its six neighbors share its
type:

- **All types**: no rim along a shared edge, and the top faces overlap by a
  hair so no water shows through the seam.
- **Village and town**: a city tile is a village (a hamlet): cottages in
  the six corner pockets around a yard, with gravel roads to every
  neighboring village and a gärdesgård along the front. Only a city with
  cities on all six sides grows into a town (see *Town* below), so a large
  cluster of cities reads as a town centre ringed by hamlets. The town
  takes the villages' roads in from the east, west, north-west and
  south-east: the gravel narrows into cobbled streets lined with houses
  that meet at a small square with a pump. Villages in the other directions
  join those roads through their neighbors. The town's yard is one smooth
  shape drawn from its centres, like drops of water running together, so
  joined towns share a rounded edge instead of hexagon corners; the
  village gravel turns to cobbles where it crosses that edge, and the
  streets and rows stop just inside it. The town's houses stand in rows packed wall to
  wall between the roads. Where towns join, the rows and the narrow
  cobbled streets between them are laid out board-wide, so they carry on
  across the tiles, and every house stays inside its own tile so two tiles
  never build on the same spot.
- **Mountain**: Swedish mountains are old and worn down, rounded rather
  than jagged. A mountain tile is a gently rolling heightfield, drawn as
  small shaded triangles: heath and spruces on the lower slopes, grey rock
  on the tops. The ground stays raised across every edge shared with
  another mountain and only slopes down towards edges facing other land, so
  a line of mountains is one continuous ridge and a cluster one broad
  massif. Each tile adds a low rounded summit, a little higher the more
  mountain neighbors it has. A lone mountain is a single rounded hill.
- **Forest**: trees run right up to edges shared with another forest.
  Elsewhere the wood thins into a grassy fringe where birches take over.
- **Grain**: field strips are laid out in board-wide coordinates, so they
  continue straight across neighboring grain tiles. Other edges get a grass
  margin and a dry-stone wall; a lone field keeps its clearance cairn.

**Town milestones.** Neighboring town centres make up one town, and the
town builds more as it gains centres (see `core/town.go`): a church, an
inn and a general store at one centre (market town); a bakery and a smithy
at two (town); a town hall on a large square, an apothecary and a school at
four (city); another church for every six centres beyond that. Landmarks go
to the oldest centres first, so nothing moves as the town grows; only the
town hall seeks the town's heart. The church and the town hall stand in the
north-east pocket of their tile, which no road crosses, facing the square,
the church in a green churchyard. Shops are townhouses with a hanging sign
(a blue tankard for the inn, a gilt kringla for the baker, a black sign
with a mortar for the apothecary); the store has barrels by the door, the
school a bell turret, and the smithy is a low tarred forge with its fire
glowing, on the plot nearest the edge of town.

Different kinds of land should meet in harmony too, not at a sharp hex
line. Each tile also knows its neighbors' types:

- **Seams**: no rim between land tiles. Both tiles paint the same strip of
  grass along the shared edge, with an uneven inner edge, and the same
  patches crossing it (placed from the edge's position on the board, so
  both sides agree). Towards a mountain the strip is heath, the color its
  slopes end in.
- **Across the seam**: a forest seeds young birches and spruces a little
  way onto the land next to it; a mountain's slope runs out in scree. Field
  margins and stone walls follow the lie of the land instead of the hex,
  with a gap here and there.
- **Road ends**: a road never stops dead at an edge. Between villages it
  carries on. A lone village's tracks lead to the land next to it, fields
  first, and narrow into a footpath that ends at something: a gate (grind)
  in the fence towards a field, a woodpile at the forest edge, a cairn
  below a mountain.

Settlements reach out into the land around them (see `core/homestead.go`).
Every farm, forest or mountain tile next to a city tile has a homestead on
the side facing the settlement, and the work is never done from a lone
building: each is a workplace, a cottage and a store around a trodden yard,
with a footpath to the nearest road (see below).

- **Croft (torp)**: a falu red cottage and a grey timber barn (lada). A
  forest croft clears a small rye field beside it; a farm croft keeps a
  stand of birches and a spruce among its strips.
- **Windmill**: a town's oldest farm neighbor gets a post mill
  (stubbmölla) with the miller's cottage and a storehouse for the grain.
- **Charcoal kiln**: a town's oldest forest neighbor gets a smoking kolmila
  on sooty ground, the collier's turf hut, a charcoal shed and stacked
  billets.
- **Quarry**: a mountain next to a settlement gets a granite outcrop with a
  fresh, reddish stepped cut and a derrick, stacked blocks, the
  stonecutter's cottage and a tool shed. The ground is levelled into a yard
  of spoil, and the summit stands back so it doesn't hide the buildings.

Trees and stooks keep off a homestead's ground, and further in front of it
than behind, so nothing hides the buildings.

Roads come in three widths, each joining the next (see `core/roads.go`):

- **Main roads** (landsväg) join the settlements, gravel with wheel ruts as
  wide as a cobbled street. They are laid one at a time from the oldest
  settlement: each new road takes the cheapest way from everything already
  joined (settlements and roads) to the nearest settlement not yet joined,
  so new roads branch off old ones and grow into arteries. Fields are cheap
  to cross, forest dearer and mountains a last resort (a pale band on the
  terrain, laid onto it like the quarry paths); roads never cross water or
  run through another settlement.
  Through a tile a road makes one smooth bend between its two edges.
- **Village streets** join the tiles of a settlement, narrower gravel that
  runs on into the town's cobbles.
- **Paths** join each homestead to a main road on its tile, or else to its
  village, which carries the path on to its yard. A homestead stands beside
  a road rather than on it, and its buildings step aside so none stands on
  or hides its path.

Trees, stooks, stones and walls keep clear of roads and paths.

Boards are drawn in two passes, all tiles' ground and sides first and then
all props back to front, so a tile's ground never hides the trees, roofs or
mountain flanks of the tile behind it.

## Småland references

- **Houses**: low timber (log) cottages with protruding log ends at the
  corners, small windows and sod roofs laid over birch bark. In this era
  many were unpainted weathered timber; falu red was a sign of wealth that
  only became common later, so villages mix the two.
- **Town**: modeled on the old wooden houses of Smedjegatan in Jönköping.
  One- and two-storey timber houses clad in standing boards, painted ochre,
  falu red, buff, pale grey or sage, with white corner boards, belts and
  window frames, and red tiled roofs (a few tarred board roofs). They stand
  on low stone plinths, close together along cobbled streets, some with a
  small gable dormer (*frontespis*) on the roof or a gateway (*port*)
  through to the yard behind, and brick or whitewashed chimneys.
- **Farm buildings**: the *härbre* (storehouse) on stone footings with an
  overhanging upper floor, kept a little apart from the houses.
- **Landscape**: *gärdesgård* roundpole fences, dry-stone walls and
  clearance cairns from the stony soil, rye strips, sheaf stooks, spruce and
  pine forest with birches, mossy granite boulders, lingonberries.
- **"Mountain"**: Småland has no alpine peaks, and even Sweden's real
  mountains are low and rounded, so this tile is a worn, rolling hill or
  ridge of granite and heath with spruces on its slopes.

## Palette

Defined in `game/internal/ui/palette.go`: muted meadow and moss greens, rye
gold, falu red, weathered grey-brown timber, granite greys, and a soft lake
blue. Accent colors (cornflower blue, lingonberry red, white and yellow
flowers) are used sparingly.

## Sources

- [Visit Småland: the dream of a red cottage](https://www.visitsmaland.se/en/discover/the-red-cottage/)
- [Visit Sweden: Swedish red houses](https://visitsweden.com/about-sweden/swedish-red-houses/)
- [Sod roof (Wikipedia)](https://en.wikipedia.org/wiki/Sod_roof)
- [Hans Högman: Swedish log houses](https://hhogman.se/loghouses.htm)
- [Fröreda Storegård, a Småland farm with 1700s character](https://visithultsfred.se/en/froreda-storegard/)
- [Fangtopia on itch.io](https://absolutelygames.itch.io/fangtopia)
