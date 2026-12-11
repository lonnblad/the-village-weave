Feature: A reign
  A game is a reign of a set number of rounds: 30, 60 or 90. When its
  last round ends the reign is over, with its score as the final score,
  and nothing more can be played. The player can then carry on, endless,
  as long as they like; the reign's final score stays as it was.

  A game can also be endless from the start, as games saved before
  reigns are.

  Background:
    Given the board:
      """
      G   C   F
      """

  Scenario: A reign ends after its last round
    Given a reign of 3 rounds
    When 2 rounds are played
    Then 1 round is left
    When 1 round is played
    Then the reign is over, with a final score of 3
    And no card can be played
    And the round can't be ended

  Scenario: Carrying on keeps the reign's final score
    Given a reign of 3 rounds
    When 3 rounds are played
    And the game carries on
    Then cards can be played again
    When 2 rounds are played
    Then the score is 5
    And the reign's final score is still 3

  Scenario: An endless game never ends
    Given an endless game
    When 100 rounds are played
    Then the reign is not over
