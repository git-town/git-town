Feature: sync the current parked branch using the "compress" sync-feature-strategy

  Background:
    Given a Git repo with origin
    And the branches
      | NAME   | TYPE   | PARENT | LOCATIONS     |
      | parked | parked | main   | local, origin |
    And the commits
      | BRANCH | LOCATION      | MESSAGE         | FILE NAME     |
      | main   | origin        | main commit     | main_file     |
      | parked | local, origin | parked commit 1 | parked_file_1 |
      |        | local         | parked commit 2 | parked_file_2 |
    And Git setting "git-town.sync-feature-strategy" is "compress"
    And the current branch is "parked"
    When I run "git-town sync"

  Scenario: result
    Then Git Town runs the commands
      | BRANCH | COMMAND                                           |
      | parked | git fetch --prune --tags                          |
      |        | git checkout main                                 |
      | main   | git -c rebase.updateRefs=false rebase origin/main |
      |        | git checkout parked                               |
      | parked | git merge --no-edit --ff main                     |
      |        | git merge --no-edit --ff origin/parked            |
      |        | git reset --soft main --                          |
      |        | git commit -m "parked commit 1"                   |
      |        | git push --force-with-lease                       |
    And all branches are now synchronized
    And these commits exist now
      | BRANCH | LOCATION      | MESSAGE         |
      | main   | local, origin | main commit     |
      | parked | local, origin | parked commit 1 |

  Scenario: undo
    When I run "git-town undo"
    Then Git Town runs the commands
      | BRANCH | COMMAND                                                                       |
      | parked | git reset --hard {{ sha-initial 'parked commit 2' }}                          |
      |        | git push --force-with-lease origin {{ sha-initial 'parked commit 1' }}:parked |
      |        | git checkout main                                                             |
      | main   | git reset --hard {{ sha 'initial commit' }}                                   |
      |        | git checkout parked                                                           |
    And the initial branches and lineage exist now
    And the initial commits exist now
