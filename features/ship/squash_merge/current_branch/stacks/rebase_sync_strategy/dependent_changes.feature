Feature: ship the oldest branch of a stack with dependent changes using the rebase sync strategy

  Background:
    Given a Git repo with origin
    And the branches
      | NAME  | TYPE    | PARENT | LOCATIONS     |
      | alpha | feature | main   | local, origin |
    And the commits
      | BRANCH | LOCATION      | MESSAGE        | FILE NAME | FILE CONTENT |
      | alpha  | local, origin | alpha commit 1 | file      | alpha 1      |
      | alpha  | local, origin | alpha commit 2 | file      | alpha 2      |
    And the branches
      | NAME | TYPE    | PARENT | LOCATIONS     |
      | beta | feature | alpha  | local, origin |
    And the commits
      | BRANCH | LOCATION      | MESSAGE       | FILE NAME | FILE CONTENT |
      | beta   | local, origin | beta commit 1 | file      | beta 1       |
      | beta   | local, origin | beta commit 2 | file      | beta 2       |
    And the branches
      | NAME  | TYPE    | PARENT | LOCATIONS     |
      | gamma | feature | beta   | local, origin |
    And the commits
      | BRANCH | LOCATION      | MESSAGE      | FILE NAME | FILE CONTENT |
      | gamma  | local, origin | gamma commit | file      | gamma        |
    And Git setting "git-town.ship-strategy" is "squash-merge"
    And Git setting "git-town.sync-feature-strategy" is "rebase"
    And the current branch is "alpha"
    When I run "git-town ship -m 'alpha done'"

  Scenario: result
    Then Git Town runs the commands
      | BRANCH | COMMAND                                                                             |
      | alpha  | git fetch --prune --tags                                                            |
      |        | git checkout main                                                                   |
      | main   | git merge --squash --ff alpha                                                       |
      |        | git commit -m "alpha done"                                                          |
      |        | git push                                                                            |
      |        | git push origin :alpha                                                              |
      |        | git checkout beta                                                                   |
      | beta   | git pull                                                                            |
      |        | git -c rebase.updateRefs=false rebase --onto main alpha                             |
      |        | git push --force-with-lease --force-if-includes                                     |
      |        | git checkout gamma                                                                  |
      | gamma  | git pull                                                                            |
      |        | git -c rebase.updateRefs=false rebase --onto beta {{ sha-initial 'beta commit 2' }} |
      |        | git push --force-with-lease --force-if-includes                                     |
      |        | git checkout main                                                                   |
      | main   | git branch -D alpha                                                                 |
    And this lineage exists now
      """
      main
        beta
          gamma
      """
    And these commits exist now
      | BRANCH | LOCATION      | MESSAGE       | FILE NAME | FILE CONTENT |
      | main   | local, origin | alpha done    | file      | alpha 2      |
      | beta   | local, origin | beta commit 1 | file      | beta 1       |
      |        |               | beta commit 2 | file      | beta 2       |
      | gamma  | local, origin | gamma commit  | file      | gamma        |

  Scenario: sync the stack after shipping
    When I run "git-town sync --all"
    Then no rebase is now in progress
    And all branches are now synchronized
    And these commits exist now
      | BRANCH | LOCATION      | MESSAGE       | FILE NAME | FILE CONTENT |
      | main   | local, origin | alpha done    | file      | alpha 2      |
      | beta   | local, origin | beta commit 1 | file      | beta 1       |
      |        |               | beta commit 2 | file      | beta 2       |
      | gamma  | local, origin | gamma commit  | file      | gamma        |

  Scenario: undo
    When I run "git-town undo"
    Then Git Town runs the commands
      | BRANCH | COMMAND                                             |
      | main   | git revert {{ sha 'alpha done' }}                   |
      |        | git push                                            |
      |        | git checkout beta                                   |
      | beta   | git reset --hard {{ sha-initial 'beta commit 2' }}  |
      |        | git push --force-with-lease --force-if-includes     |
      |        | git checkout gamma                                  |
      | gamma  | git reset --hard {{ sha-initial 'gamma commit' }}   |
      |        | git push --force-with-lease --force-if-includes     |
      |        | git branch alpha {{ sha-initial 'alpha commit 2' }} |
      |        | git push -u origin alpha                            |
      |        | git checkout alpha                                  |
    And the initial branches and lineage exist now
    And these commits exist now
      | BRANCH | LOCATION      | MESSAGE             | FILE NAME      | FILE CONTENT |
      | main   | local, origin | alpha done          | file           | alpha 2      |
      |        |               | Revert "alpha done" | file (deleted) |              |
      | alpha  | local, origin | alpha commit 1      | file           | alpha 1      |
      |        |               | alpha commit 2      | file           | alpha 2      |
      | beta   | local, origin | beta commit 1       | file           | beta 1       |
      |        |               | beta commit 2       | file           | beta 2       |
      | gamma  | local, origin | gamma commit        | file           | gamma        |
