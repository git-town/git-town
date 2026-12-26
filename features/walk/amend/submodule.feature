@skipWindows
Feature: amend changes safely in a repository with a submodule

  Background:
    Given a Git repo with origin
    And my repo has a Git submodule
    And the branches
      | NAME    | TYPE    | PARENT | LOCATIONS |
      | feature | feature | main   | local     |
    And the current branch is "feature" and the previous branch is "main"
    And local Git setting "submodule.recurse" is "false"

  Scenario Outline: stop before the command when a checkout changes the recorded submodule commit
    Given I ran "git -C submodule tag child-original"
    And I ran "git -C submodule commit --allow-empty -m changed"
    And I ran "git add submodule"
    And I ran "git commit -m bump-submodule"
    And I ran "git tag original-feature feature"
    And I ran "git tag original-main main"
    And I ran "git checkout main"
    And I ran "git -C submodule checkout child-original"
    And local Git setting "submodule.submodule.ignore" is "<ignore>"
    When I run "git-town walk --all --amend echo hello"
    Then Git Town runs the commands
      | BRANCH | COMMAND              |
      | main   | git checkout feature |
    And Git Town prints the error:
      """
      uncommitted changes exist before running the walk command
      """
    And the current branch is still "feature"
    When I run "git branch --format='%(refname:short)' --list feature --points-at original-feature"
    Then Git Town prints:
      """
      feature
      """
    When I run "git branch --format='%(refname:short)' --list main --points-at original-main"
    Then Git Town prints:
      """
      main
      """
    When I run "git -C submodule describe --tags --exact-match HEAD"
    Then Git Town prints:
      """
      child-original
      """
    Given I ran "git checkout main"
    When I run "git-town continue"
    Then Git Town runs no commands
    And Git Town prints the error:
      """
      cannot amend branch "feature" because it is not checked out
      """
    And the current branch is still "main"

    Examples:
      | ignore |
      | none   |
      | all    |

  Scenario: changes inside a submodule alone leave the parent commit untouched
    Given I ran "git tag original-feature feature"
    When I run "git-town walk --all --amend touch submodule/file"
    Then Git Town runs the commands
      | BRANCH  | COMMAND              |
      | feature | touch submodule/file |
    And Git Town prints:
      """
      Branch walk done.
      """
    When I run "git branch --format='%(refname:short)' --list feature --points-at original-feature"
    Then Git Town prints:
      """
      feature
      """
    When I run "git -C submodule status --porcelain"
    Then Git Town prints:
      """
      ?? file
      """

  Scenario: preserve an initially staged submodule change before branch checkout
    Given I ran "git -C submodule tag child-original"
    And I ran "git -C submodule commit --allow-empty -m changed"
    And I ran "git add submodule"
    And I ran "git commit -m bump-submodule"
    And I ran "git checkout main"
    And I ran "git add submodule"
    And local Git setting "submodule.submodule.ignore" is "all"
    When I run "git-town walk --all --amend echo hello"
    Then Git Town runs no commands
    And Git Town prints the error:
      """
      uncommitted changes exist before running the walk command
      """
    And Git Town does not print "git town skip"
    And the current branch is still "main"
    When I run "git-town skip"
    Then Git Town runs no commands
    And Git Town prints the error:
      """
      cannot skip before the walk reaches its first branch
      """
    And the current branch is still "main"
    When I run "git diff --cached --ignore-submodules=dirty --name-only"
    Then Git Town prints:
      """
      submodule
      """
    Given I ran "git -C submodule checkout child-original"
    And I ran "git add submodule"
    And I ran "git config submodule.recurse true"
    When I run "git-town continue"
    Then Git Town runs the commands
      | BRANCH  | COMMAND              |
      | main    | git checkout feature |
      | feature | echo hello           |
      |         | git checkout main    |
    And Git Town prints:
      """
      Branch walk done.
      """
    And the current branch is now "main"

  Scenario: undo refuses to commit edits after the initial clean check fails
    Given I ran "git -C submodule tag child-original"
    And I ran "git -C submodule commit --allow-empty -m changed"
    And I ran "git add submodule"
    And I ran "git commit -m bump-submodule"
    And I ran "git checkout main"
    And I ran "sh -c 'printf original > tracked'"
    And I ran "git add tracked"
    And I ran "git commit -m tracked"
    And I ran "git tag original-main"
    And I ran "git add submodule"
    And local Git setting "submodule.submodule.ignore" is "all"
    When I run "git-town walk --all --amend echo hello"
    Then Git Town prints the error:
      """
      uncommitted changes exist before running the walk command
      """
    Given I ran "sh -c 'printf user-edit > tracked'"
    When I run "git-town undo"
    Then Git Town prints the error:
      """
      cannot undo the amendment walk with uncommitted changes before the branch command has started
      """
    And Git Town runs no commands
    And the current branch is still "main"
    And file "tracked" still has content "user-edit"
    When I run "git branch --format='%(refname:short)' --list main --points-at original-main"
    Then Git Town prints:
      """
      main
      """
    When I run "git diff --cached --ignore-submodules=dirty --name-only"
    Then Git Town prints:
      """
      submodule
      """
    When I run "git diff --cached --ignore-submodules=dirty feature -- submodule"
    Then Git Town prints no output
    Given I ran "git -C submodule checkout child-original"
    And I ran "git add submodule"
    And I ran "git restore tracked"
    When I ran "git-town undo"
    Then the current branch is still "main"
    And no uncommitted files exist now
    When I run "git branch --format='%(refname:short)' --list main --points-at original-main"
    Then Git Town prints:
      """
      main
      """

  Scenario: undo preserves tracked edits inside the submodule
    Given I ran "sh -c 'printf original > submodule/tracked'"
    And I ran "git -C submodule add tracked"
    And I ran "git -C submodule commit -m tracked"
    And I ran "git add submodule"
    And I ran "git commit -m bump-submodule"
    And I ran "git tag original-feature feature"
    And I ran "sh -c 'printf nested-edit > submodule/tracked'"
    And local Git setting "submodule.recurse" is "true"
    And a pre-commit hook that always fails
    When I run "git-town walk --stack --amend touch command-created"
    Then Git Town prints the error:
      """
      Error: exit status 1
      """
    Given I ran "git config core.hooksPath .git/nonexistent-hooks"
    When I run "git-town undo --force"
    Then the current branch is still "feature"
    And file "submodule/tracked" still has content "nested-edit"
    When I run "git status --porcelain --ignore-submodules=dirty"
    Then Git Town prints no output
    When I run "git branch --format='%(refname:short)' --list feature --points-at original-feature"
    Then Git Town prints:
      """
      feature
      """
