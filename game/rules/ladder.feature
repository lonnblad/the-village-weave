Feature: The rank ladder
  Every settlement climbs a ladder of ranks on its own. Its size sets its
  rank, each rank brings a new need, and each tile of a fed settlement
  scores more the higher it climbs:

  | Rank        | Reached with                     | New need | Points a tile  |
  | Hamlet      | one or two city tiles            | grain, wood | 1 + centres |
  | Village     | three city tiles                 | stone    | 1 + centres    |
  | Market town | a town centre                    | flour, planks | 2 + centres |
  | Town        | a town of two centres            | charcoal | 3 + centres    |
  | City        | a town of four centres           | tools    | 4 + centres    |
  | Royal city  | a town of seven centres          | iron     | 6 + centres    |

  Points count every town centre in the settlement, so each one is worth
  building. A settlement's town rank comes from its largest town.

  The first time a settlement reaches a rank it pays a reward once, as soon
  as the board shows it: points, and goods to help with the new need.

  | Rank        | Reward                  |
  | Village     | 10 points and 3 stone    |
  | Market town | 20 points, 3 flour and 3 planks |
  | Town        | 30 points and 4 charcoal |
  | City        | 50 points, 6 flour and 3 tools |
  | Royal city  | 80 points, 8 charcoal and 3 iron |

  When two settlements grow together, the joined one keeps the highest rank
  either had been paid for, so no rank pays twice. A climb past more than
  one rank at once pays each of them.

  Ranks never drop: a hungry settlement just scores nothing that round.

  Scenario: Size sets the rank
    Given the board:
      """
      Ca  Cb      Cx
        Cc
      """
    Then the settlement at a is a village
    And the settlement at x is a hamlet

  Scenario: A town centre makes a market town
    Given the board:
      """
          C   C
        C   Cc  C
          C   C
      """
    When c is upgraded
    Then the settlement at c is a market town

  Scenario: A fed market town scores more for every tile
    Seven city tiles with one centre score 2 + 1 = 3 points each.

    Given the board:
      """
          C   C
        C   Cc  C
          C   C
      """
    When c is upgraded
    Then each tile of the settlement at c scores 3 points a round

  Scenario: A hamlet growing into a village pays its reward once
    Given the board:
      """
      Cc  .x  .y  .z
      """
    When a city is placed at x
    Then the score is 0
    When a city is placed at y
    Then the settlement at c is a village
    And the score is 10
    And the store holds 3 stone
    When a city is placed at z
    Then the score is 10

  Scenario: Raising the first town centre pays the market town's reward
    The settlement was a village already, so only the new rank pays.

    Given the board:
      """
          C   C
        C   Cc  C
          C   C
      """
    When c is upgraded
    Then the score is 20
    And the store holds 3 flour and 3 planks

  Scenario: Settlements growing together don't pay a rank twice
    Both are villages already, so joining them pays nothing.

    Given the board:
      """
      C   C   C   .x  C   C   C
      """
    When a city is placed at x
    Then the settlement at x is a village
    And the score is 0

  Scenario: Two hamlets joined into a village pay the village's reward
    Given the board:
      """
      Ca  .x  Cb
      """
    When a city is placed at x
    Then the settlement at a is a village
    And the score is 10

  Scenario: Under the old rules, ranks pay no reward and score as before
    Games saved before the ladder keep playing by their rules: a tile
    scored 1 + centres, whatever the rank, and climbing paid nothing.

    Given the old rules, before the ladder
    And the board:
      """
          C   C
        C   Cc  C
          C   C
      """
    When c is upgraded
    Then the score is 0
    And each tile of the settlement at c scores 2 points a round
