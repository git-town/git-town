Feature: reject an unknown compress strategy

  Background:
    Given a Git repo with origin
    And the branches
      | NAME    | TYPE    | PARENT | LOCATIONS     |
      | feature | feature | main   | local, origin |
    And the commits
      | BRANCH  | LOCATION      | MESSAGE  | FILE NAME | FILE CONTENT |
      | feature | local, origin | commit 1 | file_1    | content 1    |
      |         |               | commit 2 | file_2    | content 2    |
    And the current branch is "feature"
    When I run "git-town compress --strategy=zonk"

  Scenario: result
    Then Git Town runs no commands
    And Git Town prints the error:
      """
      unknown compress strategy in --strategy CLI flag: "zonk"
      """
    And the initial branches and lineage exist now
    And the initial commits exist now
