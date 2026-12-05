# The rules, as examples

Each `.feature` file here describes one part of the game's rules in
[Gherkin](https://cucumber.io/docs/gherkin/reference/): a short description
of the rule, then scenarios that show it on small boards. They run as tests
(`TestRules` in `game/internal/core`, with `bazel test //...`), so a rule
written here is a rule the game keeps.

## Drawing a board

A board is drawn in a `"""` block, with a hex every four columns and each
row shifted two columns from the one above, so tiles that touch on screen
touch here:

```
C   .x
  Fa  Kb
```

Each hex is a letter for its tile, then an optional name that later steps
use to refer to it:

| Letter | Tile |
| --- | --- |
| `F` | forest |
| `G` | field |
| `M` | mountain |
| `C` | city |
| `K` | a forest upgraded to a charcoal kiln |
| `W` | a field upgraded to a windmill |
| `.` | an empty spot, to place a tile on later |

Tiles are placed in reading order (which is also how old they are), then
the `K` and `W` tiles are upgraded. As in the game, only land a croft
works can be upgraded.

## Steps

Setting up:

- `Given the board:` followed by a drawn board
- `Given the old rules, where the croft's own tile is upgraded` (before the board)

Changing the board:

- `When a forest is placed at x` (also `a field`, `a mountain`, `a city`)
- `When a city is built over a`
- `When a is upgraded`

Checking it:

- `Then a is a croft` (also `a quarry`, `a windmill`, `a charcoal kiln`): its homestead
- `Then b is not a homestead`
- `Then b is a charcoal kiln worked by a` (also `a windmill`): a workshop
- `Then a works b and c`, `Then a works no other land`
- `Then nobody works d`
- `Then c can become a town centre`, `Then c can't become a town centre`
- `Then c is a town centre`, `Then c has a harbour at x and y`
- `Then only a city may be placed at y`
- `Then a tile at d needs a canal`, `Then a tile at d needs no canal`, `Then d has a canal`,
  `Then a mountain can't be placed at d`, `Then d's canal runs from y to e`

New steps go in `game/internal/core/rules_test.go`.
