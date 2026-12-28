@skipWindows
Feature: require a clean worktree before skipping an interrupted amendment walk

  Background:
    Given a Git repo with origin
    And the branches
      | NAME     | TYPE    | PARENT | LOCATIONS |
      | branch-1 | feature | main   | local     |
      | branch-2 | feature | main   | local     |
    And the commits
      | BRANCH   | LOCATION | MESSAGE  | FILE NAME | FILE CONTENT |
      | branch-1 | local    | commit 1 | file      | original 1\n |
      | branch-2 | local    | commit 2 | file      | original 2\n |
    And the current branch is "branch-1" and the previous branch is "branch-2"

  Scenario: a failed command leaves staged, unstaged, and untracked changes
    Given local Git setting "status.showUntrackedFiles" is "no"
    When I run "git-town walk --all --amend -- sh -c 'if test $(git branch --show-current) = branch-1; then printf staged > file && git add file && printf unstaged > file && printf untracked > new-file; exit 1; fi'"
    Then Git Town prints the error:
      """
      Error: exit status 1
      """
    When I run "git-town status"
    Then Git Town prints:
      """
      You can run "git town skip"
      """
    When I run "git-town skip --park"
    Then Git Town prints the error:
      """
      cannot skip the amendment with uncommitted changes
      """
    And Git Town runs no commands
    And the current branch is still "branch-1"
    And the initial commits exist now
    And file "file" still has content "unstaged"
    And file "new-file" still has content "untracked"
    When I run "git show :file"
    Then Git Town prints:
      """
      staged
      """
    Given I ran "git restore --source=HEAD --staged --worktree file"
    When I run "git-town skip"
    Then Git Town prints the error:
      """
      cannot skip the amendment with uncommitted changes
      """
    And Git Town runs no commands
    And file "new-file" still has content "untracked"
    Given I ran "rm new-file"
    When I run "git-town skip"
    Then Git Town prints:
      """
      Branch walk done.
      """
    And the initial commits exist now
    And the current branch is still "branch-1"
    And no uncommitted files exist now

  Scenario: a rejected commit hook leaves staged changes
    Given a formatter with name "format" is installed
    And a pre-commit hook that always fails
    When I run "git-town walk --all --amend format"
    Then Git Town prints the error:
      """
      Error: exit status 1
      """
    When I run "git-town skip"
    Then Git Town prints the error:
      """
      cannot skip the amendment with uncommitted changes
      """
    And Git Town runs no commands
    And the current branch is still "branch-1"
    And the initial commits exist now
    When I run "git diff --cached --name-status"
    Then Git Town prints something like:
      """
      M\s+file
      """
    Given I ran "git restore --source=HEAD --staged --worktree file"
    And I ran "git config core.hooksPath .git/nonexistent-hooks"
    When I run "git-town skip"
    Then Git Town prints:
      """
      Branch walk done.
      """
    And Git Town runs the commands
      | BRANCH   | COMMAND                      |
      | branch-1 | git checkout branch-2        |
      | branch-2 | format                       |
      |          | git add .                    |
      |          | git commit --amend --no-edit |
      |          | git checkout branch-1        |
    And the current branch is still "branch-1"
    And these commits exist now
      | BRANCH   | LOCATION | MESSAGE  | FILE NAME | FILE CONTENT         |
      | branch-1 | local    | commit 1 | file      | original 1           |
      | branch-2 | local    | commit 2 | file      | original 2\nnew line |
    And no uncommitted files exist now

  Scenario: a failed checkout points to continue and undo
    Given I ran "git checkout branch-2"
    And I ran "sh -c 'printf branch-2 > collision'"
    And I ran "git add collision"
    And I ran "git commit -m collision"
    And I ran "git checkout branch-1"
    And I ran "mkdir -p .git/hooks"
    And local Git setting "core.hooksPath" is ".git/hooks"
    And an uncommitted file ".git/hooks/post-commit" with content:
      """
      #!/bin/sh
      printf untracked > collision
      """
    When I run "git-town walk --all --amend -- sh -c 'printf updated >> file'"
    Then Git Town prints the error:
      """
      cannot check out branch branch-2
      """
    And Git Town prints something like:
      """
      git town continue
      """
    And Git Town prints something like:
      """
      git town undo
      """
    And Git Town does not print "git town skip"
    And the current branch is still "branch-1"
    And file "collision" still has content "untracked"
    When I run "git-town status"
    Then Git Town prints:
      """
      git town continue
      """
    And Git Town does not print "git town skip"
    When I run "git-town status --format=json"
    Then Git Town prints JSON:
      """
      {
        "state": "unfinished",
        "command": "walk",
        "end_branch": "branch-1",
        "recovery_commands": ["continue"]
      }
      """
    # Without skip the last choice is 4, so 5 leaves the default quit selected.
    When I run "git-town sync" and enter into the dialog:
      | DIALOG              | KEYS    |
      | unfinished runstate | 5 enter |
    Then Git Town prints:
      """
      Handle unfinished command: quit
      """
    Given I ran "rm collision"
    And local Git setting "core.hooksPath" is ".git/nonexistent-hooks"
    When I run "git-town skip"
    Then Git Town prints the error:
      """
      cannot skip branch "branch-2" because it is not checked out
      """
    And the current branch is still "branch-1"
    Given I ran "git checkout branch-2"
    When I run "git-town status"
    Then Git Town prints:
      """
      You can run "git town skip"
      """
    When I run "git-town status --format=json"
    Then Git Town prints JSON:
      """
      {
        "state": "unfinished",
        "command": "walk",
        "end_branch": "branch-1",
        "recovery_commands": ["continue", "skip"]
      }
      """
    Given I ran "git checkout branch-1"
    When I run "git-town continue"
    Then Git Town prints:
      """
      Branch walk done.
      """
    And the current branch is still "branch-1"
    And no uncommitted files exist now
