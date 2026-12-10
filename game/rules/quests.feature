Feature: Land quests
  A land quest marks a tile on the board and asks for it to grow within a
  few rounds. Finishing one pays points and goods as soon as the board
  shows it done; one not finished in time just lapses.

  There are two kinds:

  - grow a stand: the marked forest, field or mountain is to be part of a
    stand of a given number of tiles of its kind, joined edge to edge
  - grow a settlement: the settlement the marked city tile belongs to is to
    reach its next level, from a hamlet to a village (three city tiles),
    from a village to a town (a town centre), and from a town to one more
    town centre

  A quest only marks land with room to grow: a stand with at least two
  free spots beside it where its kind of land may go, a settlement with a
  free spot or a field or forest beside it to build over.

  There are up to two quests at a time. The first comes at the end of
  round 3, and a new one two rounds after one is finished or lapses. A
  quest whose land is built over by a city lapses with it.

  Scenario: A stand grown big enough finishes its quest
    Given the board:
      """
      Fa  Fb  .x
        .y
      """
    And a quest to grow a into a stand of 4, paying 2 stone and 10 points, due in 5 rounds
    When a forest is placed at x
    Then the quest at a is still open
    When a forest is placed at y
    Then the quest at a is done
    And the store holds 2 stone
    And the score is 10

  Scenario: Land of another kind doesn't grow a stand
    Given the board:
      """
      Fa  Fb  .x
      """
    And a quest to grow a into a stand of 3, paying 2 stone and 10 points, due in 5 rounds
    When a field is placed at x
    Then the quest at a is still open

  Scenario: A stand quest lapses when its land is built over
    Given the board:
      """
      C   Fa  Fb
      """
    And a quest to grow a into a stand of 4, paying 2 stone and 10 points, due in 5 rounds
    When a city is built over a
    Then there is no quest at a

  Scenario: A hamlet grows into a village
    It scores the quest's 20 points, and 10 more for reaching a new rank
    (see ladder.feature).

    Given the board:
      """
      Cc  .x  .y
      """
    And a quest to grow the settlement at c, paying 3 stone and 20 points, due in 6 rounds
    When a city is placed at x
    Then the quest at c is still open
    When a city is placed at y
    Then the quest at c is done
    And the score is 30

  Scenario: A village grows into a town
    Given the board:
      """
          C   C
        C   Cc  C
          C   C
      """
    And a quest to grow the settlement at c, paying 3 stone and 20 points, due in 6 rounds
    When c is upgraded
    Then the quest at c is done

  Scenario: A quest not finished in time lapses
    Given the board:
      """
      Fa  Fb  .x
      """
    And a quest to grow a into a stand of 4, paying 2 stone and 10 points, due in 5 rounds
    When 5 rounds pass
    Then there is no quest at a
    And the score is 0
