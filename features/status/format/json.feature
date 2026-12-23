@smoke
Feature: machine-readable status of the current or last Git Town command

  Background:
    Given a Git repo with origin

  Scenario: no saved command
    When I run "git-town status --format=json"
    Then Git Town prints JSON:
      """
      {
        "state": "none",
        "command": null,
        "end_branch": null,
        "recovery_commands": []
      }
      """

  Scenario: finished command
    Given I ran "git-town sync"
    When I run "git-town status --format=json"
    Then Git Town prints JSON:
      """
      {
        "state": "finished",
        "command": "sync",
        "end_branch": "main",
        "recovery_commands": ["undo"]
      }
      """

  Scenario: unfinished command
    Given the branches
      | NAME    | TYPE    | PARENT | LOCATIONS     |
      | feature | feature | main   | local, origin |
    And the commits
      | BRANCH  | LOCATION | MESSAGE                    | FILE NAME        | FILE CONTENT    |
      | main    | local    | conflicting main commit    | conflicting_file | main content    |
      | feature | local    | conflicting feature commit | conflicting_file | feature content |
    And the current branch is "feature"
    And I ran "git-town sync" and ignore the error
    When I run "git-town status --format=json"
    Then Git Town prints JSON:
      """
      {
        "state": "unfinished",
        "command": "sync",
        "end_branch": "feature",
        "recovery_commands": ["undo", "continue", "skip"]
      }
      """

  Scenario: verbose configuration does not pollute JSON
    When I run "git-town status --format=json" with these environment variables
      | GIT_TOWN_VERBOSE | true |
    Then Git Town prints JSON:
      """
      {
        "state": "none",
        "command": null,
        "end_branch": null,
        "recovery_commands": []
      }
      """

  Scenario: malformed saved state
    Given I ran "git-town sync"
    And the saved Git Town state is:
      """
      {
      """
    When I run "git-town status --format=json"
    Then Git Town prints the error:
      """
      unexpected end of JSON input
      """

  Scenario Outline: conflicting flags
    When I run "git-town status --format=json <FLAG>"
    Then Git Town prints the error:
      """
      the --format flag cannot be combined with <FLAG>
      """

    Examples:
      | FLAG      |
      | --pending |
      | --verbose |

  Scenario: empty saved state
    Given I ran "git-town sync"
    And the saved Git Town state is:
      """
      {}
      """
    When I run "git-town status --format=json"
    Then Git Town prints the error:
      """
      has no command
      """

  Scenario: explicitly versioned format
    Given I ran "git-town sync"
    When I run "git-town status --format=json-v1"
    Then Git Town prints JSON:
      """
      {
        "state": "finished",
        "command": "sync",
        "end_branch": "main",
        "recovery_commands": ["undo"]
      }
      """

  Scenario Outline: unsupported format
    When I run "git-town status --format=<FORMAT>"
    Then Git Town prints the error:
      """
      unsupported output format "<FORMAT>" in --format flag, supported formats: [json json-v1]
      """

    Examples:
      | FORMAT  |
      | json-v2 |
      | yaml    |
