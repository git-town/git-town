Feature: squash strategy orders ancestor commit messages before descendants

  Background:
    Given a Git repo with origin
    And the branches
      | NAME    | TYPE    | PARENT | LOCATIONS     |
      | feature | feature | main   | local, origin |
    And the current branch is "feature"
    And an uncommitted file "ancestor_file" with content "ancestor content"
    And an uncommitted file "child_1_file" with content "child 1 content"
    And an uncommitted file "child_2_file" with content "child 2 content"
    And I ran "git add ancestor_file"
    And I ran "git commit -m ancestor"
    And I ran "git branch side"
    And I ran "git add child_1_file"
    And I ran "git commit -m 'child 1'"
    And I ran "git checkout side"
    And I ran "git add child_2_file"
    And I ran "git commit -m 'child 2'"
    And I ran "git checkout feature"
    And I ran "git merge --no-edit side"
    And I ran "git branch -d side"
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
      | BRANCH  | LOCATION      | MESSAGE  |
      | feature | local, origin | ancestor |
    And the head commit on branch "feature" now puts message "ancestor" before messages "child 1" and "child 2"
    And file "ancestor_file" still has content "ancestor content"
    And file "child_1_file" still has content "child 1 content"
    And file "child_2_file" still has content "child 2 content"

  Scenario: undo
    When I run "git-town undo"
    Then Git Town runs the commands
      | BRANCH  | COMMAND                                                       |
      | feature | git reset --hard {{ sha 'Merge branch 'side' into feature' }} |
      |         | git push --force-with-lease --force-if-includes               |
    And the initial branches and lineage exist now
    And the initial commits exist now
