Feature: pruning an empty branch between a branch that adds a file and a branch that changes this file

  Background:
    Given a Git repo with origin
    And the branches
      | NAME        | TYPE    | PARENT | LOCATIONS     |
      | grandparent | feature | main   | local, origin |
    And the commits
      | BRANCH      | LOCATION      | MESSAGE            | FILE NAME | FILE CONTENT |
      | grandparent | local, origin | grandparent commit | file      | grandparent  |
    And the branches
      | NAME   | TYPE    | PARENT      | LOCATIONS     |
      | parent | feature | grandparent | local, origin |
      | child  | feature | parent      | local, origin |
    And the commits
      | BRANCH | LOCATION      | MESSAGE      | FILE NAME | FILE CONTENT |
      | child  | local, origin | child commit | file      | child        |
    And Git setting "git-town.sync-feature-strategy" is "rebase"
    And the current branch is "parent"
    When I run "git-town sync --prune"

  Scenario: result
    Then Git Town prints the error:
      """
      CONFLICT (modify/delete): file deleted in
      """
    And a rebase is now in progress

  Scenario: resolve and continue
    When I resolve the conflict in "file" with "child"
    And I run "git-town continue"
    Then Git Town runs the commands
      | BRANCH | COMMAND                               |
      | child  | GIT_EDITOR=true git rebase --continue |
      |        | git branch -D parent                  |
    And Git Town runs without errors
    And no rebase is now in progress
    And this lineage exists now
      """
      main
        grandparent
          child
      """

  Scenario: undo
    When I run "git-town undo"
    Then no rebase is now in progress
    And the initial branches and lineage exist now
    And the initial commits exist now
