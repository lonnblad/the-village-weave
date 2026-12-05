Feature: Crofts work the land around them
  Every field or forest next to a city gets a croft. The croft works its
  own tile and up to two more tiles of its land (joined tiles of the same
  kind). Who works which tile stays put as the board changes: new land
  joins the nearest croft that has room.

  Scenario: A croft works its own tile and two more
    Given the board:
      """
      C
        Fa  Fb  Fc  Fd
      """
    Then a is a croft
    And a works b and c
    And nobody works d

  Scenario: New land joins the croft with room, not the nearest full one
    Given the board:
      """
      C           C
        Fa  Fb  Fc
      .x  Fd
      """
    And a works b and d
    And c works no other land
    When a forest is placed at x
    Then c works x
    And a works b and d

  Scenario: A mountain beside a city is a quarry, and works only itself
    Given the board:
      """
      C
        Ma  Mb
      """
    Then a is a quarry
    And a works no other land
    And nobody works b
