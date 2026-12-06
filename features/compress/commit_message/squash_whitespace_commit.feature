Feature: squash strategy preserves whitespace-only commit messages

  Background:
    Given a Git repo with origin
    And the branches
      | NAME    | TYPE    | PARENT | LOCATIONS     |
      | feature | feature | main   | local, origin |
    And the commits
      | BRANCH | LOCATION      | MESSAGE     | FILE NAME | FILE CONTENT |
      | main   | local, origin | main commit | main_file | main content |
    And the current branch is "feature"
    And an uncommitted file "file_1" with content "content 1"
    And an uncommitted file "file_2" with content "content 2"
    And I ran "git add file_2"
    And I ran "git commit --cleanup=verbatim -m '   '"
    And I ran "git add file_1"
    And I ran "git commit -m 'commit 1'"
    And I ran "git merge --no-edit main"
    And I ran "git push"
    When I run "git-town compress --strategy=squash"

  Scenario: result
    Then Git Town runs the commands
      | BRANCH  | COMMAND                                                             |
      | feature | git fetch --prune --tags                                            |
      |         | git reset --soft main --                                            |
      |         | git -c i18n.commitEncoding=UTF-8 commit --file=- --cleanup=verbatim |
      |         | git push --force-with-lease --force-if-includes                     |
    And all branches are now synchronized
    And these commits exist now
      | BRANCH  | LOCATION      | MESSAGE     |
      | main    | local, origin | main commit |
      | feature | local, origin | commit 1    |
    And the head commit on branch "feature" now has this verbatim commit message "   \n\ncommit 1\n"
    And file "file_1" still has content "content 1"
    And file "file_2" still has content "content 2"
    And file "main_file" still has content "main content"

  Scenario: undo
    When I run "git-town undo"
    Then Git Town runs the commands
      | BRANCH  | COMMAND                                                       |
      | feature | git reset --hard {{ sha 'Merge branch 'main' into feature' }} |
      |         | git push --force-with-lease --force-if-includes               |
    And the initial branches and lineage exist now
    And the initial commits exist now
