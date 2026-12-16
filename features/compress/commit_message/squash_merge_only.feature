Feature: squash strategy retains the commit message for a merge-only range

  Background:
    Given a Git repo with origin
    And the branches
      | NAME    | TYPE    | PARENT | LOCATIONS     |
      | feature | feature | main   | local, origin |
    And the commits
      | BRANCH | LOCATION      | MESSAGE     | FILE NAME | FILE CONTENT |
      | main   | local, origin | main commit | main_file | main content |
    And the current branch is "feature"
    And an uncommitted file "merge_file" with content "merge content"
    And I ran "git merge --no-ff --no-commit main"
    And I ran "git add merge_file"
    And I ran "git commit --no-edit"
    And I ran "git push"
    When I run "git-town compress --strategy=squash"

  Scenario: result
    Then Git Town runs the commands
      | BRANCH  | COMMAND                                                             |
      | feature | git fetch --prune --tags                                            |
      |         | git reset --soft main --                                            |
      |         | git commit --cleanup=verbatim -m "Merge branch 'main' into feature" |
      |         | git push --force-with-lease --force-if-includes                     |
    And all branches are now synchronized
    And commit "Merge branch 'main' into feature" on branch "feature" now has this full commit message
      """
      Merge branch 'main' into feature
      """
    And file "main_file" still has content "main content"
    And file "merge_file" still has content "merge content"

  Scenario: undo
    When I run "git-town undo"
    Then Git Town runs the commands
      | BRANCH  | COMMAND                                                       |
      | feature | git reset --hard {{ sha 'Merge branch 'main' into feature' }} |
      |         | git push --force-with-lease --force-if-includes               |
    And the initial branches and lineage exist now
    And the initial commits exist now
