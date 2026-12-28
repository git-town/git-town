Feature: auto-resolve a phantom conflict when parent and child already contain a change from main and the parent gets shipped

  Background:
    Given a Git repo with origin
    And the commits
      | BRANCH | LOCATION      | MESSAGE     | FILE NAME | FILE CONTENT           |
      | main   | local, origin | main commit | file      | line 1\nline 2\nline 3 |
    And the branches
      | NAME     | TYPE    | PARENT | LOCATIONS     |
      | branch-1 | feature | main   | local, origin |
    And the commits
      | BRANCH   | LOCATION      | MESSAGE         | FILE NAME | FILE CONTENT                               |
      | branch-1 | local, origin | branch-1 commit | file      | line 1 changed by branch-1\nline 2\nline 3 |
    And the branches
      | NAME     | TYPE    | PARENT   | LOCATIONS     |
      | branch-2 | feature | branch-1 | local, origin |
    And the commits
      | BRANCH | LOCATION      | MESSAGE     | FILE NAME | FILE CONTENT                           |
      | main   | local, origin | main update | file      | line 1\nline 2\nline 3 changed by main |
    And Git setting "git-town.sync-feature-strategy" is "merge"
    And I ran "git-town sync" on branch "branch-2"
    And the commits
      | BRANCH   | LOCATION      | MESSAGE         | FILE NAME | FILE CONTENT                                                                   |
      | branch-2 | local, origin | branch-2 commit | file      | line 1 changed by branch-1\nline 2 changed by branch-2\nline 3 changed by main |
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
      |          | git commit --no-edit                              |
      |          | git push                                          |
    And Git Town prints:
      """
      Auto-resolved phantom merge conflict in "file".
        conflict type: parent-matches-root
        resolution: kept the version on "branch-2"
        reason: "branch-1" and "main" have the same version of this file,
                "branch-2" has that version in its reflog
      """
    And no merge is now in progress
    And file "file" now has content:
      """
      line 1 changed by branch-1
      line 2 changed by branch-2
      line 3 changed by main
      """
    And these commits exist now
      | BRANCH   | LOCATION      | MESSAGE                           |
      | main     | local, origin | main commit                       |
      |          |               | main update                       |
      |          |               | branch-1 commit                   |
      | branch-2 | local, origin | branch-1 commit                   |
      |          |               | Merge branch 'main' into branch-1 |
      |          |               | branch-2 commit                   |
      |          |               | Merge branch 'main' into branch-2 |

  Scenario: undo
    When I run "git-town undo"
    Then Git Town runs the commands
      | BRANCH   | COMMAND                                                                   |
      | branch-2 | git reset --hard {{ sha 'branch-2 commit' }}                              |
      |          | git push --force-with-lease --force-if-includes                           |
      |          | git checkout main                                                         |
      | main     | git reset --hard {{ sha 'main update' }}                                  |
      |          | git branch branch-1 {{ sha-initial 'Merge branch 'main' into branch-1' }} |
      |          | git checkout branch-2                                                     |
    And no merge is now in progress
    And the initial branches and lineage exist now
    And the initial commits exist now
