@skipWindows
Feature: amend branches from a linked worktree

  Scenario: amend both tips without changing the original worktree
    Given a Git repo with origin
    And the commits
      | BRANCH | LOCATION | MESSAGE       | FILE NAME   | FILE CONTENT |
      | main   | local    | add subfolder | nested/keep | original     |
    And the branches
      | NAME     | TYPE    | PARENT | LOCATIONS |
      | branch-1 | feature | main   | local     |
      | branch-2 | feature | main   | local     |
    And the commits
      | BRANCH   | LOCATION | MESSAGE  | FILE NAME | FILE CONTENT |
      | branch-1 | local    | commit 1 | file      | content 1\n  |
      | branch-2 | local    | commit 2 | file      | content 2\n  |
    And the current branch is "main"
    And an uncommitted file "nested/keep" with content "index value"
    And I ran "git add nested/keep"
    And an uncommitted file "nested/keep" with content "working value"
    And branch "branch-1" is active in another worktree
    When I run "git -C nested town walk --all --amend -- sh -c 'echo formatted >> file'" in the other worktree
    Then Git Town prints:
      """
      Branch walk done.
      """
    And the current branch in the other worktree is still "branch-1"
    And the current branch is still "main"
    And these commits exist now
      | BRANCH   | LOCATION        | MESSAGE       | FILE NAME   | FILE CONTENT         |
      | main     | local           | add subfolder | nested/keep | original             |
      | branch-1 | worktree        | commit 1      | file        | content 1\nformatted |
      | branch-2 | local, worktree | commit 2      | file        | content 2\nformatted |
    And file "nested/keep" still has content "working value"
    When I run "git show :nested/keep"
    Then Git Town prints something like:
      """
      ^index value$
      """
    When I run "git status --porcelain"
    Then Git Town prints something like:
      """
      ^MM nested/keep$
      """
    When I run "git status --porcelain" in the other worktree
    Then Git Town prints no output
