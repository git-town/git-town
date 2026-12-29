Feature: sync a branch whose shipped parent is active in another worktree

  Background:
    Given a Git repo with origin
    And Git setting "git-town.sync-feature-strategy" is "rebase"
    And the branches
      | NAME   | TYPE    | PARENT | LOCATIONS     |
      | parent | feature | main   | local, origin |
    And the commits
      | BRANCH | LOCATION      | MESSAGE       | FILE NAME  | FILE CONTENT |
      | parent | local, origin | parent commit | parent.txt | parent       |
    And the branches
      | NAME  | TYPE    | PARENT | LOCATIONS     |
      | child | feature | parent | local, origin |
    And the commits
      | BRANCH | LOCATION      | MESSAGE      | FILE NAME | FILE CONTENT |
      | child  | local, origin | child commit | child.txt | child        |
    And origin ships the "parent" branch using the "squash-merge" ship-strategy
    And the current branch is "child"
    And branch "parent" is active in another worktree
    When I run "git-town sync"

  Scenario: result
    Then Git Town runs the commands
      | BRANCH | COMMAND                                                  |
      | child  | git fetch --prune --tags                                 |
      |        | git checkout main                                        |
      | main   | git -c rebase.updateRefs=false rebase origin/main        |
      |        | git checkout child                                       |
      | child  | git pull                                                 |
      |        | git -c rebase.updateRefs=false rebase --onto main parent |
      |        | git push --force-with-lease --force-if-includes          |
    And this lineage exists now
      """
      main
        child
        parent
      """
