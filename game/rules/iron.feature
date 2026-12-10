Feature: Iron and tools
  The iron chain feeds back into the land: mines dig ore, ironworks smelt
  it with charcoal into iron, the town's smithy forges the iron into tools,
  and tools let a croft grow into a farmstead or forestry that works more
  land. The highest ranks need tools and iron too.

  - A mine: a mountain card played on a quarry turns it into a mine
    (costs 2 wood and 2 stone). It digs 2 ore and 1 stone a round from its
    own mountain instead of 2 stone, and works one more mountain joined to
    it, as a croft works its land, which gives 2 stone. A quarry works
    only its own mountain.
  - An ironworks: a forest card played on a charcoal kiln turns it into an
    ironworks (costs 3 stone and 2 planks). The kiln still burns its 3
    charcoal, and each round the ironworks smelts up to 3 ore with as much
    charcoal from what is left over (the store) into as much iron.
  - A smithy: every town of two centres or more has one. Each round it
    forges up to 1 iron per town centre from the store into as many
    tools: 2 in a town of two centres, 4 in a city of four. The ironworks
    smelt first, so iron made in a round can be forged the same round.
  - A farmstead or forestry: a field card played on a farm croft's own
    tile, or a forest card on a forest croft's own, grows it (costs 2
    tools and 2 wood). It then works up to 4 more tiles of its kind
    instead of 2: the land beside it joins as it comes, as for any croft.
  - From city up, every town centre needs a tool a round; from royal city
    up, an iron as well. Reaching city pays 3 tools, and royal city 3 iron,
    with their rewards.

  Scenario: A quarry becomes a mine and digs ore
    Given the board:
      """
      C   Ma
      """
    When a mountain card is played on a
    Then a is a mine
    And a yields 2 ore and 1 stone

  Scenario: A mine works a second mountain for stone
    Given the board:
      """
      C   Ma  Mb  Mc
      """
    Then a works no other land
    When a mountain card is played on a
    Then a works b
    And nobody works c
    And b yields 2 stone

  Scenario: Before mines worked more land, a mine dug only ore
    Given the old rules, before mines worked more land
    And the board:
      """
      C   Ma  Mb
      """
    When a mountain card is played on a
    Then a yields 2 ore
    And a works no other land

  Scenario: Only a quarry becomes a mine
    Given the board:
      """
      C   Ma  Mb
      """
    Then a mountain card can't be played on b

  Scenario: A charcoal kiln becomes an ironworks
    Given the board:
      """
      C
        Fa  Kb
      """
    When a forest card is played on b
    Then b is an ironworks worked by a
    And b yields 3 charcoal

  Scenario: An ironworks smelts ore and charcoal from the store into iron
    Given the board:
      """
      C
        Fa  Kb
      """
    And a forest card is played on b
    And the store has 5 ore and 10 charcoal
    Then the round turns 3 ore and 3 charcoal into 3 iron

  Scenario: An ironworks smelts only as much ore as there is
    Given the board:
      """
      C
        Fa  Kb
      """
    And a forest card is played on b
    And the store has 1 ore and 10 charcoal
    Then the round turns 1 ore and 1 charcoal into 1 iron

  Scenario: A town's smithy forges iron into tools
    Given the board:
      """
            C   C   C
          C   Ca  Cb  C
            C   C   C
      """
    And a and b are town centres
    And the store has 5 iron
    Then the round turns 2 iron into 2 tools

  Scenario: Iron made in a round is forged the same round
    Given the board:
      """
                    C   C   C
                  C   Ca  Cb  C
            Kk  Ff  C   C   C
      """
    And a and b are town centres
    And a forest card is played on k
    And the store has 3 ore and 3 charcoal
    Then the round turns 3 ore and 3 charcoal into 1 iron and 2 tools

  Scenario: A bigger town's smithy forges more
    Given a town of 4 centres at t
    And the store has 9 iron
    Then the round turns 4 iron into 4 tools

  Scenario: Before walls, a smithy forged 2 tools whatever the town's size
    Given the old rules, before walls
    And a town of 4 centres at t
    And the store has 9 iron
    Then the round turns 2 iron into 2 tools

  Scenario: A croft grows into a farmstead that works more land
    Given the board:
      """
      C
        Ga  Gb  Gc  Gd  Ge
      """
    Then a works b and c
    When a field card is played on a
    Then a is a farmstead
    And a works b, c, d and e

  Scenario: A forest croft grows into a forestry
    Given the board:
      """
      C
        Fa  Fb  Fc  Fd  Fe  Ff
      """
    When a forest card is played on a
    Then a is a forestry
    And a works b, c, d and e
    And nobody works f

  Scenario: A city needs tools for its town centres
    Given a town of 4 centres at t
    Then the settlement at t is a city
    And the settlement at t needs 4 flour, 4 charcoal, 4 planks, 4 tools and 4 stone (for its wall) a round besides its houses' needs

  Scenario: Under the old rules there is no iron
    Games saved before iron keep playing by their rules: no mines,
    ironworks or grown crofts, and smithies forge nothing.

    Given the old rules, before iron
    And the board:
      """
      C   Ma
      """
    Then a mountain card can't be played on a
