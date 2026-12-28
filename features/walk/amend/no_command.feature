Feature: a command is required to walk with --amend

  Scenario: reject an interactive walk with --amend
    Given a Git repo with origin
    And an uncommitted file
    When I run "git-town walk --all --amend"
    Then Git Town runs no commands
    And Git Town prints the error:
      """
      --amend requires a command to run on each branch
      """
    And the current branch is still "main"
    And the uncommitted file still exists

  Scenario: reject commandless --amend before opening the repo
    Given I am outside a Git repo
    When I run "git-town walk --all --amend"
    Then Git Town prints the error:
      """
      --amend requires a command to run on each branch
      """
