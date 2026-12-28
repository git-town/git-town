Feature: ship a branch with parked and prototype children using the rebase sync strategy

  Background:
    Given a Git repo with origin
    And the branches
      | NAME   | TYPE    | PARENT | LOCATIONS     |
      | parent | feature | main   | local, origin |
    And the commits
      | BRANCH | LOCATION      | MESSAGE       |
      | parent | local, origin | parent commit |
    And the branches
      | NAME      | TYPE      | PARENT | LOCATIONS     |
      | parked    | parked    | parent | local, origin |
      | prototype | prototype | parent | local         |
    And the commits
      | BRANCH    | LOCATION      | MESSAGE          |
      | parked    | local, origin | parked commit    |
      | prototype | local         | prototype commit |
    And Git setting "git-town.ship-strategy" is "squash-merge"
    And Git setting "git-town.sync-feature-strategy" is "rebase"
    And Git setting "git-town.sync-prototype-strategy" is "rebase"
    And the current branch is "parent"
    When I run "git-town ship -m 'parent done'"

  Scenario: result
    Then Git Town runs the commands
      | BRANCH    | COMMAND                                                  |
      | parent    | git fetch --prune --tags                                 |
      |           | git checkout main                                        |
      | main      | git merge --squash --ff parent                           |
      |           | git commit -m "parent done"                              |
      |           | git push                                                 |
      |           | git push origin :parent                                  |
      |           | git checkout parked                                      |
      | parked    | git pull                                                 |
      |           | git -c rebase.updateRefs=false rebase --onto main parent |
      |           | git push --force-with-lease --force-if-includes          |
      |           | git checkout prototype                                   |
      | prototype | git -c rebase.updateRefs=false rebase --onto main parent |
      |           | git checkout main                                        |
      | main      | git branch -D parent                                     |
    And this lineage exists now
      """
      main
        parked
        prototype
      """
    And these commits exist now
      | BRANCH    | LOCATION      | MESSAGE          |
      | main      | local, origin | parent done      |
      | parked    | local, origin | parked commit    |
      | prototype | local         | prototype commit |
