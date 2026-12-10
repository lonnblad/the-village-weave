Feature: Palisades and town walls
  A town feels safe inside its walls. There are no attacks: a wall is a
  need like flour, and something to see. It comes with the settlement's
  rank and has to be kept up each round:

  | Rank          | Round the settlement | Upkeep a round           |
  | Town          | a palisade           | 1 wood per town centre   |
  | City and up   | a stone wall         | 1 stone per town centre  |

  The stone wall takes the place of the palisade, so a city keeps up only
  its wall. The town watch keeps the wall's towers, with the tools a city
  needs.

  The wall runs along the settlement's edges towards other land, with a
  gate where a road leaves. Towards water there is no wall: it ends in a
  tower at the shore, and where a canal leaves the harbour a water gate
  spans it.

  Scenario: A town keeps up a palisade
    Given the board:
      """
            C   C   C
          C   Ca  Cb  C
            C   C   C
      """
    And a and b are town centres
    Then the settlement at a has a palisade
    And the settlement at a needs 2 flour, 2 charcoal, 2 planks and 2 wood a round besides its houses' needs

  Scenario: A city keeps up a stone wall instead
    Given a town of 4 centres at t
    Then the settlement at t has a stone wall
    And the settlement at t needs 4 flour, 4 charcoal, 4 planks, 4 tools and 4 stone a round besides its houses' needs

  Scenario: A market town has no wall yet
    Given the board:
      """
          C   C
        C   Cc  C
          C   C
      """
    When c is upgraded
    Then the settlement at c has no wall

  Scenario: Under the old rules there are no walls
    Games saved before walls keep playing by their rules.

    Given the old rules, before walls
    And the board:
      """
            C   C   C
          C   Ca  Cb  C
            C   C   C
      """
    And a and b are town centres
    Then the settlement at a has no wall
    And the settlement at a needs 2 flour, 2 charcoal, 2 planks a round besides its houses' needs
