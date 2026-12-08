Feature: Orders
  Now and then a settlement sends an order: it asks for goods, to be
  delivered within a few rounds. An order is delivered from the store, when
  the player chooses, and pays points and goods in return: a trade, such as
  charcoal for stone. It asks for about two rounds of what the land
  yields, and some of what the store holds, so that handing it over is a
  real choice. An order that isn't delivered in time just lapses;
  another comes along later.

  There is one order at a time. The first comes at the end of round 2, and
  a new one two rounds after the last was delivered or lapsed.

  Scenario: Delivering an order trades the goods in the store
    Given the board:
      """
      Cc  F
      """
    And an order from c for 6 charcoal, paying 3 stone and 20 points, due in 3 rounds
    And the store has 8 charcoal
    When the order is delivered
    Then the store holds 2 charcoal and 3 stone
    And the score is 20
    And there is no order

  Scenario: An order can't be delivered before the store holds enough
    Given the board:
      """
      Cc  F
      """
    And an order from c for 6 charcoal, paying 3 stone and 20 points, due in 3 rounds
    And the store has 5 charcoal
    Then the order can't be delivered yet
    And the store holds 5 charcoal

  Scenario: An order still open on its last round can be delivered
    Given the board:
      """
      Cc  F
      """
    And an order from c for 6 charcoal, paying 3 stone and 20 points, due in 3 rounds
    When 2 rounds pass
    Then the order is still open

  Scenario: An order not delivered in time lapses, with nothing lost
    Given the board:
      """
      Cc  F
      """
    And an order from c for 6 charcoal, paying 3 stone and 20 points, due in 3 rounds
    And the store has 5 charcoal
    When 3 rounds pass
    Then there is no order
    And the store holds 5 charcoal
    And the score is 0
