Feature: pruning an empty branch whose child conflicts with main in several files using the rebase sync strategy

  Background:
    Given a Git repo with origin
    And the commits
      | BRANCH | LOCATION      | MESSAGE     | FILE NAME | FILE CONTENT |
      | main   | local, origin | base commit | file_1    | base         |
    And the branches
      | NAME   | TYPE    | PARENT | LOCATIONS     |
      | parent | feature | main   | local, origin |
      | child  | feature | parent | local, origin |
    And the commits
      | BRANCH | LOCATION      | MESSAGE        | FILE NAME | FILE CONTENT |
      | child  | local, origin | child commit 1 | file_1    | child 1      |
      | child  | local         | child commit 2 | file_2    | child 2      |
      | main   | local, origin | main commit 1  | file_1    | main 1       |
      | main   | local, origin | main commit 2  | file_2    | main 2       |
    And Git setting "git-town.sync-feature-strategy" is "rebase"
    And the current branch is "parent"
    When I run "git-town sync --prune"

  Scenario: result
    Then Git Town runs the commands
      | BRANCH | COMMAND                                                                   |
      | parent | git fetch --prune --tags                                                  |
      |        | git -c rebase.updateRefs=false rebase --onto main {{ sha 'base commit' }} |
      |        | git checkout child                                                        |
      | child  | git push origin :parent                                                   |
      |        | git -c rebase.updateRefs=false rebase --onto main parent                  |
    And Git Town prints the error:
      """
      CONFLICT (content): Merge conflict in file_1
      """
    And a rebase is now in progress

  Scenario: resolve and continue
    When I resolve the conflict in "file_1" with "resolved 1"
    And I run "git-town continue"
    And I resolve the conflict in "file_2" with "resolved 2"
    And I run "git-town continue"
    Then Git Town runs the commands
      | BRANCH | COMMAND                               |
      | child  | GIT_EDITOR=true git rebase --continue |
      |        | git branch -D parent                  |
      |        | git checkout main                     |
    And Git Town runs without errors
    And no rebase is now in progress
    And this lineage exists now
      """
      main
        child
      """
    And these commits exist now
      | BRANCH | LOCATION      | MESSAGE        | FILE NAME | FILE CONTENT |
      | main   | local, origin | base commit    | file_1    | base         |
      |        |               | main commit 1  | file_1    | main 1       |
      |        |               | main commit 2  | file_2    | main 2       |
      | child  | local         | child commit 1 | file_1    | resolved 1   |
      |        |               | child commit 2 | file_2    | resolved 2   |
      |        | origin        | child commit 1 | file_1    | child 1      |

  Scenario: undo
    When I run "git-town undo"
    Then no rebase is now in progress
    And the initial branches and lineage exist now
    And the initial commits exist now
