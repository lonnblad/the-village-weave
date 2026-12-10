Feature: Sawmills and planks
  A forest a croft works can become a charcoal kiln or a sawmill: playing
  a forest card on it offers the choice. A sawmill costs 2 wood and 1
  stone, and it is a workshop like a kiln, worked by the croft beside it.

  Each round a sawmill saws 2 planks and sends 1 wood on as it is, so
  building one doesn't take all of a forest's wood away from the towns.
  (A plain worked forest gives 2 wood, a kiln 3 charcoal.)

  Planks are the town's first building material: from a market town up,
  every town centre needs a plank a round, as it needs a flour. Reaching
  market town pays 3 planks along with its flour, to start.

  Scenario: A sawmill is a workshop, worked by the croft beside it
    Given the board:
      """
      C
        Fa  Sb
      """
    Then a is a croft
    And b is a sawmill worked by a
    And b is not a homestead

  Scenario: A sawmill saws planks and sends on some wood
    Given the board:
      """
      C
        Fa  Sb
      """
    Then b yields 2 planks and 1 wood

  Scenario: Only land a croft works can become a sawmill
    Given the board:
      """
      C
        Fa  Fb  Fc  Fd
      """
    Then a sawmill can't be built at a
    And a sawmill can't be built at d
    And a sawmill can be built at b

  Scenario: A town centre needs a plank
    Given the board:
      """
          C   C
        C   Cc  C
          C   C
      """
    When c is upgraded
    Then the settlement at c needs 1 flour and 1 planks a round besides its houses' needs

  Scenario: Reaching market town pays planks to start
    Given the board:
      """
          C   C
        C   Cc  C
          C   C
      """
    When c is upgraded
    Then the store holds 3 flour and 3 planks

  Scenario: Under the old rules, towns need no planks
    Games saved before sawmills keep playing by their rules.

    Given the old rules, before sawmills
    And the board:
      """
          C   C
        C   Cc  C
          C   C
      """
    When c is upgraded
    Then the settlement at c needs 1 flour a round besides its houses' needs
    And the store holds 3 flour
