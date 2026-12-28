Feature: auto-complete flag values

  Background:
    Given I am outside a Git repo

  Scenario: order
    When I run "git-town __complete branch --order ''"
    Then Git Town prints:
      """
      asc
      desc
      """

  Scenario: compress strategy
    When I run "git-town __complete compress --strategy ''"
    Then Git Town prints:
      """
      fixup
      squash
      """

  Scenario: ship strategy
    When I run "git-town __complete ship --strategy ''"
    Then Git Town prints:
      """
      api
      always-merge
      fast-forward
      squash-merge
      """

  Scenario: branch type
    When I run "git-town __complete switch --type ''"
    Then Git Town prints:
      """
      main
      perennial
      feature
      parked
      contribution
      observed
      prototype
      """
