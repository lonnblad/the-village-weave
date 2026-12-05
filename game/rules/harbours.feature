Feature: Harbour towns and canals
  A city ringed by cities can be upgraded to a town centre. A town by the
  sea may leave up to two gaps in its ring, as long as the water in them
  is open to the sea: water that reaches past the edge of the land, not a
  lake shut in by it. The upgrade builds a harbour on that water.

  Only a city may be built in a harbour's water. Land laid where it would
  shut a harbour off from the sea needs a canal through it (2 more stone),
  which keeps the way open. No canal can be cut through a mountain, so a
  mountain can't go there at all. Land laid later across a canal's end
  turns the canal, as a road would, to the nearest other water round it,
  the open sea first.

  Scenario: A ring of four cities with the sea in its gaps can become a town centre
    Given the board:
      """
            C   C
          C   Cc  .x
            .y  C
      """
    Then c can become a town centre
    When c is upgraded
    Then c is a town centre
    And c has a harbour at x and y

  Scenario: A ring needs at least four cities
    Given the board:
      """
            C   .w
          C   Cc  .x
            .y  C
      """
    Then c can't become a town centre

  Scenario: A lake shut in by land is no harbour
    Given the board:
      """
            C   C
          C   Cc  .x
        F   .y  C
          F   F
      """
    Then c can't become a town centre

  Scenario: Only a city may be built in a harbour's water
    Given the board:
      """
            C   C
          C   Cc  .x
            .y  C
      """
    When c is upgraded
    Then only a city may be placed at y
    When a city is placed at y
    Then c is a town centre
    And c has a harbour at x

  Scenario: Land that would shut a harbour off from the sea needs a canal
    Given the board:
      """
            C   C
          C   Cc  .x
        .a  .y  C
          .b  .d
      """
    When c is upgraded
    And a forest is placed at a
    And a forest is placed at b
    Then a tile at d needs a canal
    When a field is placed at d
    Then d has a canal
    And c is a town centre
    And c has a harbour at x and y

  Scenario: Land that leaves the harbour a way out needs no canal
    Given the board:
      """
            C   C
          C   Cc  .x
        .a  .y  C
          .b  .d
      """
    When c is upgraded
    And a forest is placed at a
    Then a tile at b needs no canal

  Scenario: No canal can be cut through a mountain
    Given the board:
      """
            C   C
          C   Cc  .x
        .a  .y  C
          .b  .d
      """
    When c is upgraded
    And a forest is placed at a
    And a forest is placed at b
    Then a mountain can't be placed at d

  Scenario: A canal turns to the nearest water when land is laid across its end
    Given the board:
      """
            C   C
          C   Cc  .x
        .a  .y  C
          .b  .d  .e
            .w  .f
      """
    When c is upgraded
    And a forest is placed at a
    And a forest is placed at b
    And a field is placed at d
    Then d's canal runs from y to f
    When a forest is placed at f
    Then d's canal runs from y to e
    And c is a town centre
