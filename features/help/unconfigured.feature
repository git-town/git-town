Feature: show help even if the current repo misses configuration

  Scenario Outline:
    Given a Git repo with origin
    And Git Town is not configured
    When I run "<COMMAND>"
    Then Git Town prints:
      """
      Usage:
        git-town [flags]
        git-town [command]
      """

    Examples:
      | COMMAND       |
      | git-town      |
      | git-town help |
