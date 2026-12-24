Feature: auto-resolve phantom merge conflicts in several files

  Background:
    Given a Git repo with origin
    And the commits
      | BRANCH | LOCATION      | MESSAGE       | FILE NAME | FILE CONTENT   |
      | main   | local, origin | main commit 1 | file-1    | line 1\nline 2 |
      |        |               | main commit 2 | file-2    | line 1\nline 2 |
    And the branches
      | NAME     | TYPE    | PARENT | LOCATIONS     |
      | branch-1 | feature | main   | local, origin |
    And the commits
      | BRANCH   | LOCATION      | MESSAGE           | FILE NAME | FILE CONTENT                       |
      | branch-1 | local, origin | branch-1 commit 1 | file-1    | line 1 changed by branch-1\nline 2 |
      |          |               | branch-1 commit 2 | file-2    | line 1 changed by branch-1\nline 2 |
    And the branches
      | NAME     | TYPE    | PARENT   | LOCATIONS     |
      | branch-2 | feature | branch-1 | local, origin |
    And the commits
      | BRANCH   | LOCATION | MESSAGE           | FILE NAME | FILE CONTENT                                           |
      | branch-2 | local    | branch-2 commit 1 | file-1    | line 1 changed by branch-1\nline 2 changed by branch-2 |
      |          |          | branch-2 commit 2 | file-2    | line 1 changed by branch-1\nline 2 changed by branch-2 |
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
      |          | git checkout --ours file-1                        |
      |          | git add file-1                                    |
      |          | git checkout --ours file-2                        |
      |          | git add file-2                                    |
      |          | git commit --no-edit                              |
      |          | git merge --no-edit --ff origin/branch-2          |
      |          | git push                                          |
    And Git Town prints:
      """
      Auto-resolved phantom merge conflict in "file-1".
        conflict type: parent-matches-root
        resolution: kept the version on "branch-2"
        reason: "branch-1" and "main" have the same version of this file,
                "branch-2" has that version in its reflog
      """
    And Git Town prints:
      """
      Auto-resolved phantom merge conflict in "file-2".
        conflict type: parent-matches-root
        resolution: kept the version on "branch-2"
        reason: "branch-1" and "main" have the same version of this file,
                "branch-2" has that version in its reflog
      """
    And no merge is now in progress
    And file "file-1" now has content:
      """
      line 1 changed by branch-1
      line 2 changed by branch-2
      """
    And file "file-2" now has content:
      """
      line 1 changed by branch-1
      line 2 changed by branch-2
      """

  Scenario: undo
    When I run "git-town undo"
    Then Git Town runs the commands
      | BRANCH   | COMMAND                                                                           |
      | branch-2 | git reset --hard {{ sha 'branch-2 commit 2' }}                                    |
      |          | git push --force-with-lease origin {{ sha-initial 'branch-1 commit 2' }}:branch-2 |
      |          | git checkout main                                                                 |
      | main     | git reset --hard {{ sha 'main commit 2' }}                                        |
      |          | git branch branch-1 {{ sha-initial 'branch-1 commit 2' }}                         |
      |          | git checkout branch-2                                                             |
    And no merge is now in progress
    And the initial commits exist now
