@skipWindows
Feature: amend each branch tip in a stack independently

  Scenario: the amended child retains the original parent commit
    Given a Git repo with origin
    And the branches
      | NAME   | TYPE    | PARENT | LOCATIONS |
      | parent | feature | main   | local     |
    And the commits
      | BRANCH | LOCATION | MESSAGE               | FILE NAME | FILE CONTENT |
      | parent | local    | parent tip\n\nParent. | file      | parent\n     |
    And the branches
      | NAME  | TYPE    | PARENT | LOCATIONS |
      | child | feature | parent | local     |
    And the commits
      | BRANCH | LOCATION | MESSAGE             | FILE NAME | FILE CONTENT |
      | child  | local    | child tip\n\nChild. | file      | child\n      |
    And the current branch is "child" and the previous branch is "parent"
    And a formatter with name "format" is installed
    And I ran "git tag original-parent parent"
    And I ran "git tag original-child child"
    When I run "git-town walk --stack --amend format"
    Then Git Town runs the commands
      | BRANCH | COMMAND                      |
      | child  | git checkout parent          |
      | parent | format                       |
      |        | git add .                    |
      |        | git commit --amend --no-edit |
      |        | git checkout child           |
      | child  | format                       |
      |        | git add .                    |
      |        | git commit --amend --no-edit |
    And the current branch is now "child"
    And these commits exist now
      | BRANCH | LOCATION | MESSAGE    | FILE NAME | FILE CONTENT     |
      | parent | local    | parent tip | file      | parent\nnew line |
      | child  | local    | parent tip | file      | parent           |
      |        |          | child tip  | file      | child\nnew line  |
    And commit "parent tip" on branch "parent" now has this full commit message
      """
      parent tip

      Parent.
      """
    And commit "child tip" on branch "child" now has this full commit message
      """
      child tip

      Child.
      """
    And no uncommitted files exist now
    When I run "git branch --format='%(refname:short)' --list parent --points-at original-parent"
    Then Git Town prints no output
    When I run "git branch --format='%(refname:short)' --list child --points-at original-child"
    Then Git Town prints no output
    When I run "git tag --points-at child^ original-parent"
    Then Git Town prints:
      """
      original-parent
      """
    When I run "git branch --contains parent --list child"
    Then Git Town prints no output
