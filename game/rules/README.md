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
| `S` | a forest upgraded to a sawmill |
| `.` | an empty spot, to place a tile on later |

Tiles are placed in reading order (which is also how old they are), then
the `K`, `W` and `S` tiles are upgraded. As in the game, only land a croft
works can be upgraded.

## Steps

Setting up:

- `Given the board:` followed by a drawn board
- `Given the old rules, where the croft's own tile is upgraded` (before the board)
- `Given the old rules, before the ladder` (before the board)
- `Given the old rules, before sawmills` (before the board)
- `Given the old rules, before iron` (before the board)
- `Given the old rules, before walls` (before the board)
- `Given the old rules, before mines worked more land` (before the board)
- `Given a reign of 3 rounds`, `Given an endless game`, `When the game carries on`
- `Then 1 round is left`, `Then the reign is over, with a final score of 3`, `Then the reign is not over`,
  `Then the reign's final score is still 3`, `Then no card can be played`, `Then cards can be played again`,
  `Then the round can't be ended`

Changing the board:

- `When a forest is placed at x` (also `a field`, `a mountain`, `a city`)
- `When a city is built over a`
- `When a is upgraded`
- `When a forest card is played on b` (also `a field`, `a mountain`, `a city`): as the game plays it, making a mine, ironworks, farmstead or forestry where it would

Checking it:

- `Then a is a croft` (also `a quarry`, `a windmill`, `a charcoal kiln`, `a sawmill`, `a mine`, `a farmstead`, `a forestry`): its homestead
- `Then b is not a homestead`
- `Then b is a charcoal kiln worked by a` (also `a windmill`, `a sawmill`, `an ironworks`): a workshop
- `Then b yields 2 planks and 1 wood`
- `Then a sawmill can be built at b`, `Then a sawmill can't be built at a`
- `Then a mountain card can't be played on b` (also `can`)
- `Then the round turns 3 ore and 3 charcoal into 3 iron`: what the ironworks and smithies make
- `Given a and b are town centres`, `Given a town of 4 centres at t`
- `Then a works b and c`, `Then a works no other land`
- `Then nobody works d`
- `Then c can become a town centre`, `Then c can't become a town centre`
- `Then c is a town centre`, `Then c has a harbour at x and y`
- `Then only a city may be placed at y`
- `Then a tile at d needs a canal`, `Then a tile at d needs no canal`, `Then d has a canal`,
  `Then a mountain can't be placed at d`, `Then d's canal runs from y to e`

Orders and land quests (played as a game on the board, with an empty
store; goods are written like `6 charcoal` or `3 stone and 2 flour`):

- `Given an order from c for 6 charcoal, paying 3 stone and 20 points, due in 3 rounds`
- `Given a quest to grow a into a stand of 4, paying 2 stone and 10 points, due in 5 rounds`
- `Given a quest to grow the settlement at c, paying 3 stone and 20 points, due in 6 rounds`
- `Given the store has 8 charcoal`
- `When the order is delivered`, `When 3 rounds pass` (the round moves on), `When 3 rounds are played` (each ended, scoring)
- `Then the store holds 2 charcoal and 3 stone`, `Then the score is 20`
- `Then the order can't be delivered yet`, `Then the order is still open`, `Then there is no order`
- `Then the quest at a is done`, `Then the quest at a is still open`, `Then there is no quest at a`

Ranks (the board is played as a game too, and what is on it at the start
counts as paid for):

- `Then the settlement at c is a village` (also `a hamlet`, `a market town`, `a town`, `a city`, `a royal city`)
- `Then each tile of the settlement at c scores 3 points a round`
- `Then the settlement at c needs 1 flour and 1 planks a round besides its houses' needs`
  (its houses' needs are a grain and a wood per tile, and a stone too from
  three tiles; a note in brackets, like `4 stone (for its wall)`, is left out)
- `Then the settlement at a has a palisade` (also `a stone wall`, `no wall`)

New steps go in `game/internal/core/rules_test.go`.
