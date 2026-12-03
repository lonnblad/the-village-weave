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
- **Village**: roads run from the yard to each neighboring village and meet
  at the shared edge. Buildings sit in the six corner pockets, which roads
  never cross. Front edges that don't lead to another village get a
  gärdesgård.
- **Mountain**: a ridge runs towards each neighboring mountain, with a
  shoulder hill halfway, a low saddle at the edge and bare bedrock beneath,
  so a line of mountain tiles becomes one ridge. Everything grows with the
  number of mountain neighbors. With three or more, a tile becomes part of
  a massif: bare rock and scree instead of heath (heath only on edges facing
  other land), and one wide, tall peak whose flanks run into its
  neighbors' peaks, so a cluster reads as one big mountain.

Boards are drawn in two passes, all tiles' ground and sides first and then
all props back to front, so a tile's ground never hides the trees, roofs or
mountain flanks of the tile behind it.
- **Forest**: trees run right up to edges shared with another forest.
  Elsewhere the wood thins into a grassy fringe where birches take over.
- **Grain**: field strips are laid out in board-wide coordinates, so they
  continue straight across neighboring grain tiles. Other edges get a grass
  margin and a dry-stone wall; a lone field keeps its clearance cairn.

## Småland references

- **Houses**: low timber (log) cottages with protruding log ends at the
  corners, small windows and sod roofs laid over birch bark. In this era
  many were unpainted weathered timber; falu red was a sign of wealth that
  only became common later, so villages mix the two.
- **Farm buildings**: the *härbre* (storehouse) on stone footings with an
  overhanging upper floor, kept a little apart from the houses.
- **Landscape**: *gärdesgård* roundpole fences, dry-stone walls and
  clearance cairns from the stony soil, rye strips, sheaf stooks, spruce and
  pine forest with birches, mossy granite boulders, lingonberries.
- **"Mountain"**: Småland has no alpine peaks, so this tile is rounded
  granite hills with lichen, heather and a few spruces.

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
