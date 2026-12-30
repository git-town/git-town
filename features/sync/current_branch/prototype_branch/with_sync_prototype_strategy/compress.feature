Feature: sync the current prototype branch using the "compress" sync-prototype-strategy

  Background:
    Given a local Git repo
    And the branches
      | NAME      | TYPE      | PARENT | LOCATIONS |
      | prototype | prototype | main   | local     |
    And the commits
      | BRANCH    | LOCATION | MESSAGE        | FILE NAME    |
      | main      | local    | main commit    | main_file    |
      | prototype | local    | local commit 1 | local_file_1 |
      |           |          | local commit 2 | local_file_2 |
    And Git setting "git-town.sync-feature-strategy" is "merge"
    And Git setting "git-town.sync-prototype-strategy" is "compress"
    And the current branch is "prototype"
    When I run "git-town sync"

  Scenario: result
    Then Git Town runs the commands
      | BRANCH    | COMMAND                        |
      | prototype | git merge --no-edit --ff main  |
      |           | git reset --soft main --       |
      |           | git commit -m "local commit 1" |
    And the initial branches and lineage exist now
    And all branches are now synchronized
    And these commits exist now
      | BRANCH    | LOCATION | MESSAGE        |
      | main      | local    | main commit    |
      | prototype | local    | local commit 1 |

  Scenario: undo
    When I run "git-town undo"
    Then Git Town runs the commands
      | BRANCH    | COMMAND                                             |
      | prototype | git reset --hard {{ sha-initial 'local commit 2' }} |
    And the initial branches and lineage exist now
    And the initial commits exist now
