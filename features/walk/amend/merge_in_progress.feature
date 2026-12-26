@skipWindows
Feature: leave an in-progress merge intact during an amendment walk

  Background:
    Given a Git repo with origin
    And the branches
      | NAME    | TYPE      | PARENT | LOCATIONS |
      | feature | feature   | main   | local     |
      | source  | perennial |        | local     |
    And the commits
      | BRANCH  | LOCATION | MESSAGE        | FILE NAME | FILE CONTENT |
      | main    | local    | original main  | main-file | main content |
      | feature | local    | feature change | file      | content      |
    And I ran "git checkout source"
    And I ran "git commit --allow-empty -m divergent"
    And I ran "git checkout main"
    And I ran "git tag original-main main"
    And I ran "git tag original-feature feature"

  Scenario: refuse to start the walk during a clean merge
    Given I ran "git merge --no-ff --no-commit source"
    When I run "git status --porcelain"
    Then Git Town prints no output
    When I run "git-town walk --all --amend echo unexpected"
    Then Git Town prints the error:
      """
      cannot amend during a merge
      """
    And Git Town runs no commands
    And the current branch is still "main"
    When I run "git branch --format='%(refname:short)' --list main --points-at original-main"
    Then Git Town prints:
      """
      main
      """
    When I run "git branch --format='%(refname:short)' --list source --points-at MERGE_HEAD"
    Then Git Town prints:
      """
      source
      """

  Scenario: preserve the merge started by the walk command through recovery
    When I run "git-town walk --all --amend -- git merge --no-ff --no-commit source"
    Then Git Town prints the error:
      """
      cannot amend during a merge
      """
    And the current branch is now "feature"
    When I run "git-town skip"
    Then Git Town prints the error:
      """
      cannot amend during a merge
      """
    And Git Town runs no commands
    When I run "git-town undo"
    Then Git Town prints the error:
      """
      cannot amend during a merge
      """
    And Git Town runs no commands
    And the current branch is still "feature"
    When I run "git branch --format='%(refname:short)' --list feature --points-at original-feature"
    Then Git Town prints:
      """
      feature
      """
    When I run "git branch --format='%(refname:short)' --list source --points-at MERGE_HEAD"
    Then Git Town prints:
      """
      source
      """
    Given I ran "git merge --abort"
    When I run "git-town continue"
    Then Git Town prints:
      """
      Branch walk done.
      """
    And the current branch is now "main"

  Scenario: do not rerun a failed command while its merge is pending
    When I run "git-town walk --all --amend -- sh -c 'if test -f .git/attempted; then git merge --abort 2>/dev/null || true; else touch .git/attempted && git merge --no-ff --no-commit source; exit 1; fi'"
    Then Git Town prints the error:
      """
      Error: exit status 1
      """
    And the current branch is now "feature"
    When I run "git-town continue"
    Then Git Town runs no commands
    And Git Town prints the error:
      """
      cannot amend during a merge
      """
    And the current branch is still "feature"
    When I run "git branch --format='%(refname:short)' --list source --points-at MERGE_HEAD"
    Then Git Town prints:
      """
      source
      """
    Given I ran "git merge --abort"
    When I run "git-town continue"
    Then Git Town prints:
      """
      Branch walk done.
      """
    And the current branch is now "main"
