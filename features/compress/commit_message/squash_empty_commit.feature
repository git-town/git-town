Feature: squash strategy preserves an empty commit message

  Background:
    Given a Git repo with origin
    And the branches
      | NAME    | TYPE    | PARENT | LOCATIONS     |
      | feature | feature | main   | local, origin |
    And the commits
      | BRANCH | LOCATION      | MESSAGE     | FILE NAME | FILE CONTENT |
      | main   | local, origin | main commit | main_file | main content |
    And the current branch is "feature"
    And an uncommitted file "empty_file" with content "empty content"
    And I ran "git add empty_file"
    And I ran "git commit --allow-empty-message --cleanup=verbatim -m ''"
    And I ran "git merge --no-edit main"
    And I ran "git push"
    When I run "git-town compress --strategy=squash"

  Scenario: result
    Then Git Town runs the commands
      | BRANCH  | COMMAND                                                                                   |
      | feature | git fetch --prune --tags                                                                  |
      |         | git reset --soft main --                                                                  |
      |         | git -c i18n.commitEncoding=UTF-8 commit --file=- --cleanup=verbatim --allow-empty-message |
      |         | git push --force-with-lease --force-if-includes                                           |
    And all branches are now synchronized
    And the head commit on branch "feature" now has this verbatim commit message ""
    And file "empty_file" still has content "empty content"
    And file "main_file" still has content "main content"

  Scenario: undo
    When I run "git-town undo"
    Then Git Town runs the commands
      | BRANCH  | COMMAND                                                       |
      | feature | git reset --hard {{ sha 'Merge branch 'main' into feature' }} |
      |         | git push --force-with-lease --force-if-includes               |
    And the initial branches and lineage exist now
    And the initial commits exist now
