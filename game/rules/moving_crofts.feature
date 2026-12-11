Feature: A croft moves when a city is built over it
  When a city is built over a croft, the croft moves onto its own land
  beside the city, taking its farmstead or forestry with it, and goes on
  working as much land as it did.

  It moves onto land it worked that isn't a workshop. Should all its land
  beside the city be windmills, kilns, sawmills or ironworks, and some of
  its land would go unworked (or it was a farmstead or forestry), the
  workshop built last makes room: it moves onto a tile of the croft's land
  that isn't a workshop, the nearest, and the croft moves onto its tile.
  Only with no such tile left is the workshop taken down, its cost going
  back to the store. A farmstead or forestry with no land beside the city
  to move onto is given up, and its cost goes back to the store.

  Scenario: A forestry moves onto its land beside the city
    Given the board:
      """
      C
        Fa  Fb  Fc  Fd
      """
    When a forest card is played on a
    And a city card is played on a
    Then b is a forestry
    And b works c and d
    And the store holds nothing

  Scenario: A workshop moves to make room for the croft
    Only the kiln is beside the new city: it moves onto the forest beyond
    it, and the croft moves onto its tile.

    Given the board:
      """
      C
        Fa
          Kb  Fc
      """
    And a works b and c
    When a city card is played on a
    Then b is a croft
    And c is a charcoal kiln worked by b
    And the store holds nothing

  Scenario: A workshop with nowhere to move is taken down and paid back
    Given the board:
      """
      C
        Fa
          Kb  Kc
      """
    And a works b and c
    When a city card is played on a
    Then b is a croft
    And c is a charcoal kiln worked by b
    And the store holds 2 stone

  Scenario: The workshop built last is the one that makes room
    Here b was upgraded before c.

    Given the board:
      """
      C
        Fa
      Kb  Kc  Fd
      """
    When a forest card is played on a
    Then a works b, c and d
    When a city card is played on a
    Then c is a forestry
    And d is a charcoal kiln worked by c
    And b is a charcoal kiln
    And the store holds nothing

  Scenario: A workshop stays when no land would go unworked
    Given the board:
      """
      C
        Fa
          Kb
      """
    When a city card is played on a
    Then b is a charcoal kiln
    And the store holds nothing

  Scenario: A forestry with nowhere to move is given up and paid back
    Given the board:
      """
      C   Fa
      """
    When a forest card is played on a
    And a city card is played on a
    Then the store holds 2 tools and 2 wood

  Scenario: Under the old rules the land the croft leaves goes unworked
    Games saved before crofts moved keep playing by their rules.

    Given the old rules, before crofts moved
    And the board:
      """
      C
        Fa
          Kb  Fc
      """
    And a works b and c
    When a city card is played on a
    Then b is a charcoal kiln
    And b works no other land
    And nobody works c
    And the store holds nothing
