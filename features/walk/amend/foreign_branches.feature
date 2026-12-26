@skipWindows
Feature: leave observed and contribution branches untouched during an amendment walk

  Background:
    Given a Git repo with origin
    And the branches
      | NAME     | TYPE         | PARENT   | LOCATIONS     |
      | branch-1 | feature      | main     | local, origin |
      | branch-2 | observed     | branch-1 | local, origin |
      | branch-3 | contribution | branch-2 | local, origin |
      | branch-4 | feature      | branch-3 | local, origin |
    And the commits
      | BRANCH   | LOCATION | MESSAGE  | FILE NAME | FILE CONTENT |
      | branch-1 | local    | commit 1 | file      | content 1\n  |
      | branch-2 | local    | commit 2 | file      | content 2\n  |
      | branch-3 | local    | commit 3 | file      | content 3\n  |
      | branch-4 | local    | commit 4 | file      | content 4\n  |
    And the current branch is "branch-3" and the previous branch is "branch-4"
    And a formatter with name "format" is installed
    And I ran "git tag original-observed branch-2"
    And I ran "git tag original-contribution branch-3"

  Scenario Outline: visit both owned branches without running the formatter on foreign branches
    When I run "git-town walk <scope> --amend format"
    Then Git Town runs the commands
      | BRANCH   | COMMAND                      |
      | branch-3 | git checkout branch-1        |
      | branch-1 | format                       |
      |          | git add .                    |
      |          | git commit --amend --no-edit |
      |          | git checkout branch-4        |
      | branch-4 | format                       |
      |          | git add .                    |
      |          | git commit --amend --no-edit |
      |          | git checkout branch-3        |
    And the current branch is now "branch-3"
    And no uncommitted files exist now
    And these commits exist now
      | BRANCH   | LOCATION | MESSAGE  | FILE NAME | FILE CONTENT        |
      | branch-1 | local    | commit 1 | file      | content 1\nnew line |
      | branch-2 | local    | commit 2 | file      | content 2           |
      | branch-3 | local    | commit 3 | file      | content 3           |
      | branch-4 | local    | commit 4 | file      | content 4\nnew line |
    When I run "git branch --format='%(refname:short)' --list branch-2 --points-at original-observed"
    Then Git Town prints:
      """
      branch-2
      """
    When I run "git branch --format='%(refname:short)' --list branch-3 --points-at original-contribution"
    Then Git Town prints:
      """
      branch-3
      """

    Examples:
      | scope   |
      | --all   |
      | --stack |

  Scenario: an ordinary walk visits observed and contribution branches
    When I run "git-town walk --stack echo hello"
    Then Git Town runs the commands
      | BRANCH   | COMMAND               |
      | branch-3 | git checkout branch-1 |
      | branch-1 | echo hello            |
      |          | git checkout branch-2 |
      | branch-2 | echo hello            |
      |          | git checkout branch-3 |
      | branch-3 | echo hello            |
      |          | git checkout branch-4 |
      | branch-4 | echo hello            |
      |          | git checkout branch-3 |
    And the current branch is now "branch-3"

  Scenario: an amendment walk with no eligible branches runs no command
    Given I ran "git-town observe branch-1"
    And I ran "git-town contribute branch-4"
    When I run "git-town walk --all --amend format"
    Then Git Town runs no commands
    And the current branch is now "branch-3"
    And the initial commits exist now
    And no uncommitted files exist now
