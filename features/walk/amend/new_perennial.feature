@messyoutput @skipWindows
Feature: skip the branch made perennial in the parent dialog

  Scenario Outline: visit the child after making its parent perennial
    Given a Git repo with origin
    And the branches
      | NAME | TYPE    | PARENT | LOCATIONS |
      | root | feature |        | local     |
    And I ran "git branch child root"
    And Git Town parent setting for branch "child" is "root"
    And the commits
      | BRANCH | LOCATION | MESSAGE      | FILE NAME | FILE CONTENT |
      | root   | local    | root commit  | file      | root\n       |
      | child  | local    | child commit | file      | child\n      |
    And the current branch is "root"
    And a formatter with name "format" is installed
    And I ran "git-town feature root child"
    And I ran "git tag original-root root"
    When I run "git-town walk <scope> --amend format" and enter into the dialogs:
      | DIALOG                   | KEYS     |
      | parent branch for "root" | up enter |
    Then Git Town prints:
      """
      Branch walk done.
      """
    And Git Town runs the commands
      | BRANCH | COMMAND                      |
      | root   | git checkout child           |
      | child  | format                       |
      |        | git add .                    |
      |        | git commit --amend --no-edit |
      |        | git checkout root            |
    And branch "root" now has type "perennial"
    When I run "git config --get git-town-branch.child.branchtype"
    Then Git Town prints:
      """
      feature
      """
    When I run "git config --get git-town.perennial-branches"
    Then Git Town prints:
      """
      root
      """
    When I run "git-town walk <scope> --amend format"
    Then Git Town runs the commands
      | BRANCH | COMMAND                      |
      | root   | git checkout child           |
      | child  | format                       |
      |        | git add .                    |
      |        | git commit --amend --no-edit |
      |        | git checkout root            |
    And branch "root" still has type "perennial"
    When I run "git branch --format='%(refname:short)' --list root --points-at original-root"
    Then Git Town prints:
      """
      root
      """

    Examples:
      | scope   |
      | --all   |
      | --stack |
