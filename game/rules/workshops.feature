Feature: Windmills and charcoal kilns
  Playing a field card on a field a croft works builds a windmill there,
  and a forest card on a forest it works builds a charcoal kiln. A croft's
  own tile can't be upgraded, so the croft stays beside its workshop.

  Scenario: A kiln is a workshop, worked by the croft beside it
    Given the board:
      """
      C
        Fa  Kb
      """
    Then a is a croft
    And b is a charcoal kiln worked by a
    And b is not a homestead

  Scenario: A kiln stays a workshop when a city grows beside it
    Given the board:
      """
      C   .x
        Fa  Kb
      """
    When a city is placed at x
    Then b is a charcoal kiln worked by a
    And b is not a homestead

  Scenario: When a kiln's croft is built over, a croft with room takes it on
    Given the board:
      """
      C       .y
        Fa  Kb  Fc
      """
    And a works b and c
    When a city is placed at y
    Then c is a croft
    And b is a charcoal kiln worked by a
    When a city is built over a
    Then b is a charcoal kiln worked by c

  Scenario: When no croft has room, the collier moves in and works the kiln
    The kiln gets a cottage of its own when a city is beside it. It works
    only its own tile: the land around it waits for a croft with room.

    Given the board:
      """
      C
        Fa
          Kb  Fc
      """
    And a works b and c
    When a city is built over a
    Then b is a charcoal kiln
    And b works no other land
    And nobody works c

  Scenario: Under the old rules, the croft's own tile became the kiln
    Games saved before windmills and kilns moved onto worked land (version
    2 saves) keep playing by these rules.

    Given the old rules, where the croft's own tile is upgraded
    And the board:
      """
      C
        Fa  Fb
      """
    When a is upgraded
    Then a is a charcoal kiln
    And a works b
