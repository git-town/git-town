Feature: machine-readable status outside a Git repository

  Scenario: no Git repository
    Given I am outside a Git repo
    When I run "git-town status --format=json"
    Then Git Town prints the error:
      """
      this is not a Git repository
      """
