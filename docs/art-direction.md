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
  a light and a shaded side. No outlines on props; tiles get a thin rim.
- **Variation**: props are placed from a seed per board position, so the
  same tile type looks a little different in different places.

## Connecting tiles

Tiles of the same type that sit next to each other should read as one
piece of land. Each tile's art knows which of its six neighbors share its
type:

- **All types**: no rim along a shared edge, and the top faces overlap by a
  hair so no water shows through the seam.
- **Village and town**: a lone city tile is a village: cottages in the six
  corner pockets around a yard, tracks leading out, and a gärdesgård along
  the front. City tiles next to each other grow into a wooden town instead
  (see *Town* below). Its houses stand on lots laid out on a board-wide
  grid, so rows of houses and the cobbled streets in front of them carry
  straight on across neighboring town tiles. Every lot belongs to the tile
  its center lies in, and each house fits inside its lot, so houses from
  two tiles never overlap. Every fourth row is left open as a wider street,
  and narrow alleys cut across the rows. Edges facing other land become
  kitchen gardens with apple trees and a red plank fence. The more town
  neighbors a tile has, the denser and taller it gets, and a tile with five
  or six opens into a small market square with a pump.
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
