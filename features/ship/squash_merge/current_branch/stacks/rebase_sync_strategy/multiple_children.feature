Feature: ship a branch with several children using the rebase sync strategy

  Background:
    Given a Git repo with origin
    And the branches
      | NAME   | TYPE    | PARENT | LOCATIONS     |
      | parent | feature | main   | local, origin |
    And the commits
      | BRANCH | LOCATION      | MESSAGE         | FILE NAME | FILE CONTENT |
      | parent | local, origin | parent commit 1 | file      | parent 1     |
      | parent | local, origin | parent commit 2 | file      | parent 2     |
    And the branches
      | NAME    | TYPE    | PARENT | LOCATIONS     |
      | child-1 | feature | parent | local, origin |
      | child-2 | feature | parent | local         |
    And the commits
      | BRANCH  | LOCATION      | MESSAGE           | FILE NAME | FILE CONTENT |
      | child-1 | local, origin | child-1 commit    | file      | child-1      |
      | child-1 | local         | unpushed commit   | file      | unpushed     |
      | child-2 | local         | local-only commit | file      | child-2      |
    And Git setting "git-town.ship-strategy" is "squash-merge"
    And Git setting "git-town.sync-feature-strategy" is "rebase"
    And the current branch is "child-2"
    When I run "git-town ship parent -m 'parent done'"

  Scenario: result
    Then Git Town runs the commands
      | BRANCH  | COMMAND                                                  |
      | child-2 | git fetch --prune --tags                                 |
      |         | git checkout main                                        |
      | main    | git merge --squash --ff parent                           |
      |         | git commit -m "parent done"                              |
      |         | git push                                                 |
      |         | git push origin :parent                                  |
      |         | git checkout child-1                                     |
      | child-1 | git pull                                                 |
      |         | git -c rebase.updateRefs=false rebase --onto main parent |
      |         | git push --force-with-lease --force-if-includes          |
      |         | git checkout child-2                                     |
      | child-2 | git -c rebase.updateRefs=false rebase --onto main parent |
      |         | git branch -D parent                                     |
    And this lineage exists now
      """
      main
        child-1
        child-2
      """
    And these commits exist now
      | BRANCH  | LOCATION      | MESSAGE           | FILE NAME | FILE CONTENT |
      | main    | local, origin | parent done       | file      | parent 2     |
      | child-1 | local, origin | child-1 commit    | file      | child-1      |
      |         |               | unpushed commit   | file      | unpushed     |
      | child-2 | local         | local-only commit | file      | child-2      |

  Scenario: undo
    When I run "git-town undo"
    Then the initial branches and lineage exist now
    And these commits exist now
      | BRANCH  | LOCATION      | MESSAGE              | FILE NAME      | FILE CONTENT |
      | main    | local, origin | parent done          | file           | parent 2     |
      |         |               | Revert "parent done" | file (deleted) |              |
      | parent  | local, origin | parent commit 1      | file           | parent 1     |
      |         |               | parent commit 2      | file           | parent 2     |
      | child-1 | local, origin | child-1 commit       | file           | child-1      |
      |         | local         | unpushed commit      | file           | unpushed     |
      | child-2 | local         | local-only commit    | file           | child-2      |
