Feature: auto-resolve a phantom merge conflict that is listed before a real merge conflict

  Background:
    Given a Git repo with origin
    And the commits
      | BRANCH | LOCATION      | MESSAGE       | FILE NAME | FILE CONTENT   |
      | main   | local, origin | main commit 1 | file      | line 1\nline 2 |
      |        |               | main commit 2 | other     | other content  |
    And the branches
      | NAME     | TYPE    | PARENT | LOCATIONS     |
      | branch-1 | feature | main   | local, origin |
    And the commits
      | BRANCH   | LOCATION      | MESSAGE         | FILE NAME | FILE CONTENT                       |
      | branch-1 | local, origin | branch-1 commit | file      | line 1 changed by branch-1\nline 2 |
    And the branches
      | NAME     | TYPE    | PARENT   | LOCATIONS     |
      | branch-2 | feature | branch-1 | local, origin |
    And the commits
      | BRANCH   | LOCATION      | MESSAGE           | FILE NAME | FILE CONTENT                                           |
      | branch-2 | local         | branch-2 commit 1 | file      | line 1 changed by branch-1\nline 2 changed by branch-2 |
      |          |               | branch-2 commit 2 | other     | change by branch-2                                     |
      | main     | local, origin | main commit 3     | other     | change by main                                         |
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
      CONFLICT (content): Merge conflict in other
      """
    And a merge is now in progress
    And file "file" now has content:
      """
      line 1 changed by branch-1
      <<<<<<< HEAD
      line 2 changed by branch-2
      =======
      line 2
      >>>>>>> main
      """
    And file "other" now has content:
      """
      <<<<<<< HEAD
      change by branch-2
      =======
      change by main
      >>>>>>> main
      """

  Scenario: undo
    When I run "git-town undo"
    Then Git Town runs the commands
      | BRANCH   | COMMAND                                                 |
      | branch-2 | git merge --abort                                       |
      |          | git checkout main                                       |
      | main     | git reset --hard {{ sha 'main commit 3' }}              |
      |          | git branch branch-1 {{ sha-initial 'branch-1 commit' }} |
      |          | git checkout branch-2                                   |
    And no merge is now in progress
    And the initial commits exist now
