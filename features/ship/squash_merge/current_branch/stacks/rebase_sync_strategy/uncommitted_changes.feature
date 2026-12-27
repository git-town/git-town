Feature: ship the parent of another branch with uncommitted changes using the rebase sync strategy

  Background:
    Given a Git repo with origin
    And the branches
      | NAME   | TYPE    | PARENT | LOCATIONS     |
      | parent | feature | main   | local, origin |
    And the commits
      | BRANCH | LOCATION      | MESSAGE       |
      | parent | local, origin | parent commit |
    And the branches
      | NAME  | TYPE    | PARENT | LOCATIONS     |
      | child | feature | parent | local, origin |
    And the commits
      | BRANCH | LOCATION      | MESSAGE      |
      | child  | local, origin | child commit |
    And Git setting "git-town.ignore-uncommitted" is "true"
    And Git setting "git-town.ship-strategy" is "squash-merge"
    And Git setting "git-town.sync-feature-strategy" is "rebase"
    And the current branch is "parent"
    And an uncommitted file
    When I run "git-town ship -m 'parent done'"

  Scenario: result
    Then Git Town runs the commands
      | BRANCH | COMMAND                                                  |
      | parent | git fetch --prune --tags                                 |
      |        | git add -A                                               |
      |        | git stash -m "Git Town WIP"                              |
      |        | git checkout main                                        |
      | main   | git merge --squash --ff parent                           |
      |        | git commit -m "parent done"                              |
      |        | git push                                                 |
      |        | git push origin :parent                                  |
      |        | git checkout child                                       |
      | child  | git pull                                                 |
      |        | git -c rebase.updateRefs=false rebase --onto main parent |
      |        | git push --force-with-lease --force-if-includes          |
      |        | git checkout main                                        |
      | main   | git branch -D parent                                     |
      |        | git stash pop                                            |
      |        | git restore --staged .                                   |
    And the uncommitted file still exists

  Scenario: undo
    When I run "git-town undo"
    Then the initial branches and lineage exist now
    And the uncommitted file still exists
