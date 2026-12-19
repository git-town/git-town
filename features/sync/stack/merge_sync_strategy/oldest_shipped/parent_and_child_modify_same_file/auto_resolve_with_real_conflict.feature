Feature: report auto-resolved phantom merge conflicts when another file has a real merge conflict

  Background:
    Given a Git repo with origin
    And the commits
      | BRANCH | LOCATION      | MESSAGE      | FILE NAME | FILE CONTENT     |
      | main   | local, origin | main commit  | file      | line 1 \n line 2 |
      |        |               | extra commit | extra     | extra content    |
    And the branches
      | NAME     | TYPE    | PARENT | LOCATIONS     |
      | branch-1 | feature | main   | local, origin |
    And the commits
      | BRANCH   | LOCATION      | MESSAGE         | FILE NAME | FILE CONTENT                         |
      | branch-1 | local, origin | branch-1 commit | file      | line 1 changed by branch-1 \n line 2 |
    And the branches
      | NAME     | TYPE    | PARENT   | LOCATIONS     |
      | branch-2 | feature | branch-1 | local, origin |
    And the commits
      | BRANCH   | LOCATION | MESSAGE                | FILE NAME | FILE CONTENT                                             |
      | branch-2 | local    | branch-2 commit        | file      | line 1 changed by branch-1 \n line 2 changed by branch-2 |
      |          |          | branch-2 changes extra | extra     | extra content of branch-2                                |
    And the commits
      | BRANCH | LOCATION      | MESSAGE            | FILE NAME | FILE CONTENT          |
      | main   | local, origin | main changes extra | extra     | extra content of main |
    And Git setting "git-town.sync-feature-strategy" is "merge"
    And origin ships the "branch-1" branch using the "squash-merge" ship-strategy
    And the current branch is "branch-2"
    When I run "git-town sync"

  Scenario: result
    Then Git Town runs the commands
      | BRANCH   | COMMAND                                           |
      | branch-2 | git fetch --prune --tags                          |
      |          | git checkout main                                 |
      | main     | git -c rebase.updateRefs=false rebase origin/main |
      |          | git branch -D branch-1                            |
      |          | git checkout branch-2                             |
      | branch-2 | git merge --no-edit --ff main                     |
      |          | git checkout --ours file                          |
      |          | git add file                                      |
    And Git Town prints the error:
      """
      Auto-resolved phantom merge conflict in "file".
        conflict type: parent-matches-root
        resolution: kept the version on "branch-2"
        reason: "branch-1" and "main" have the same version of this file,
                "branch-2" has that version in its reflog
      """
    And Git Town prints the error:
      """
      CONFLICT (content): Merge conflict in extra
      """
    And a merge is now in progress

  Scenario: undo
    When I run "git-town undo"
    Then Git Town runs the commands
      | BRANCH   | COMMAND                                                 |
      | branch-2 | git merge --abort                                       |
      |          | git checkout main                                       |
      | main     | git reset --hard {{ sha 'main changes extra' }}         |
      |          | git branch branch-1 {{ sha-initial 'branch-1 commit' }} |
      |          | git checkout branch-2                                   |
    And no merge is now in progress
    And the initial commits exist now
