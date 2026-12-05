Feature: Crofts work the land around them
  Every field or forest next to a city gets a croft. The croft works its
  own tile and up to two more tiles of its land (joined tiles of the same
  kind), always joined to it. Who works which tile stays put as the board
  changes: new land joins the nearest croft with room that it touches.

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
      C               C
        Fa  Fb  Fc  Fd
                  .x
      """
    And a works b and c
    And d works no other land
    When a forest is placed at x
    Then d works x
    And a works b and c

  Scenario: A mountain beside a city is a quarry, and works only itself
    Given the board:
      """
      C
        Ma  Mb
      """
    Then a is a quarry
    And a works no other land
    And nobody works b

  Scenario: Land cut off from its croft joins the croft it touches
    A croft's land is always joined to it. When a city makes a croft of
    land between it and some of its land, that land goes to a croft with
    room that it touches.

    Given the board:
      """
      C   .x
        Ga  Gb
              Gc
      """
    And a works b and c
    When a city is placed at x
    Then b is a croft
    And b works c
    And a works no other land

  Scenario: Land only joins a croft it touches
    Here x touches only a's land, and a is full. d has room, but its land
    doesn't reach x, so x waits.

    Given the board:
      """
      C               C
        Ga  Gb  Gc  Gd
              .x
      """
    And a works b and c
    And d is a croft
    When a field is placed at x
    Then nobody works x
    And d works no other land
