@smoke
Feature: machine-readable status of the current or last Git Town command

  Background:
    Given a Git repo with origin

  Scenario: no saved command
    When I run "git-town status --json"
    Then Git Town prints:
      """
      {"schema_version":1,"state":"none","command":null,"end_branch":null,"recovery_commands":[]}
      """

  Scenario: finished command
    Given I ran "git-town sync"
    When I run "git-town status --json"
    Then Git Town prints:
      """
      {"schema_version":1,"state":"finished","command":"sync","end_branch":null,"recovery_commands":["undo"]}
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
    And I run "git-town sync"
    When I run "git-town status --json"
    Then Git Town prints:
      """
      {"schema_version":1,"state":"unfinished","command":"sync","end_branch":"feature","recovery_commands":["undo","continue","skip"]}
      """

  Scenario: verbose configuration does not pollute JSON
    When I run "git-town status --json" with these environment variables
      | GIT_TOWN_VERBOSE | true |
    Then Git Town prints:
      """
      {"schema_version":1,"state":"none","command":null,"end_branch":null,"recovery_commands":[]}
      """

  Scenario: outside a Git repository
    Given I am outside a Git repo
    When I run "git-town status --json"
    Then Git Town prints the error:
      """
      this is not a Git repository
      """

  Scenario: inspecting obsolete configuration without migrating it
    Given Git setting "git-town.sync-before-ship" is "true"
    When I run "git-town status --json"
    Then Git Town prints:
      """
      {"schema_version":1,"state":"none","command":null,"end_branch":null,"recovery_commands":[]}
      """
