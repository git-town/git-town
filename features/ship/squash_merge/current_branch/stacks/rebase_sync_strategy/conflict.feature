Feature: a descendent conflicts with new changes on main when shipping its parent using the rebase sync strategy

  Background:
    Given a Git repo with origin
    And the branches
      | NAME   | TYPE    | PARENT | LOCATIONS     |
      | parent | feature | main   | local, origin |
    And the commits
      | BRANCH | LOCATION      | MESSAGE       | FILE NAME   | FILE CONTENT |
      | parent | local, origin | parent commit | parent_file | parent       |
    And the branches
      | NAME  | TYPE    | PARENT | LOCATIONS     |
      | child | feature | parent | local, origin |
    And the commits
      | BRANCH | LOCATION      | MESSAGE      | FILE NAME        | FILE CONTENT |
      | child  | local, origin | child commit | conflicting_file | child        |
      | main   | local, origin | main commit  | conflicting_file | main         |
    And Git setting "git-town.ship-strategy" is "squash-merge"
    And Git setting "git-town.sync-feature-strategy" is "rebase"
    And the current branch is "parent"
    When I run "git-town ship -m 'parent done'"

  Scenario: result
    Then Git Town runs the commands
      | BRANCH | COMMAND                                                  |
      | parent | git fetch --prune --tags                                 |
      |        | git checkout main                                        |
      | main   | git merge --squash --ff parent                           |
      |        | git commit -m "parent done"                              |
      |        | git push                                                 |
      |        | git push origin :parent                                  |
      |        | git checkout child                                       |
      | child  | git pull                                                 |
      |        | git -c rebase.updateRefs=false rebase --onto main parent |
    And Git Town prints the error:
      """
      CONFLICT (add/add): Merge conflict in conflicting_file
      """
    And Git Town prints the error:
      """
      To continue after having resolved conflicts, run "git town continue".
      """
    And a rebase is now in progress

  Scenario: undo
    When I run "git-town undo"
    Then no rebase is now in progress
    And the initial branches and lineage exist now
    And these commits exist now
      | BRANCH | LOCATION      | MESSAGE              | FILE NAME             | FILE CONTENT |
      | main   | local, origin | main commit          | conflicting_file      | main         |
      |        |               | parent done          | parent_file           | parent       |
      |        |               | Revert "parent done" | parent_file (deleted) |              |
      | parent | local, origin | parent commit        | parent_file           | parent       |
      | child  | local, origin | child commit         | conflicting_file      | child        |

  Scenario: resolve and continue
    When I resolve the conflict in "conflicting_file" with "resolved"
    And I run "git-town continue"
    Then Git Town runs the commands
      | BRANCH | COMMAND                                         |
      | child  | GIT_EDITOR=true git rebase --continue           |
      |        | git push --force-with-lease --force-if-includes |
      |        | git checkout main                               |
      | main   | git branch -D parent                            |
    And no rebase is now in progress
    And this lineage exists now
      """
      main
        child
      """
    And these commits exist now
      | BRANCH | LOCATION      | MESSAGE      | FILE NAME        | FILE CONTENT |
      | main   | local, origin | main commit  | conflicting_file | main         |
      |        |               | parent done  | parent_file      | parent       |
      | child  | local, origin | child commit | conflicting_file | resolved     |
