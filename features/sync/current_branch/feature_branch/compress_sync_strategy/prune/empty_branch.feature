Feature: prune an empty branch using the compress sync strategy

  Background:
    Given a Git repo with origin
    And the branches
      | NAME   | TYPE    | PARENT | LOCATIONS     |
      | parent | feature | main   | local, origin |
      | child  | feature | parent | local, origin |
    And the commits
      | BRANCH | LOCATION      | MESSAGE      |
      | child  | local, origin | child commit |
    And Git setting "git-town.sync-feature-strategy" is "compress"
    And the current branch is "parent"
    When I run "git-town sync --prune"

  Scenario: result
    Then Git Town runs the commands
      | BRANCH | COMMAND                  |
      | parent | git fetch --prune --tags |
      |        | git checkout child       |
      | child  | git push origin :parent  |
      |        | git branch -D parent     |
    And this lineage exists now
      """
      main
        child
      """
    And the branches are now
      | REPOSITORY    | BRANCHES    |
      | local, origin | main, child |
    And the initial commits exist now

  Scenario: undo
    When I run "git-town undo"
    Then the initial branches and lineage exist now
    And the initial commits exist now
