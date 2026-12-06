@messyoutput
Feature: preserve config file values when migrating Git metadata via the short path

  Background:
    Given a Git repo with origin
    And the committed configuration file:
      """
      [sync]
      auto-sync = true
      """
    And the main branch is "main"
    And global Git setting "git-town.sync-tags" is "false"
    And local Git setting "git-town.auto-sync" is "false"
    And local Git setting "git-town.feature-regex" is "user-.*"
    When I run "git-town init" and enter into the dialogs:
      | DIALOG          | KEYS       |
      | welcome         | enter      |
      | aliases         | enter      |
      | main branch     | enter      |
      | origin hostname | enter      |
      | forge type      | enter      |
      | enter all       | enter      |
      | config storage  | down enter |

  Scenario: result
    Then Git Town runs the commands
      | COMMAND                                   |
      | git config --unset git-town.auto-sync     |
      | git config --unset git-town.feature-regex |
      | git config --unset git-town.main-branch   |
    And global Git setting "git-town.sync-tags" is still "false"
    And local Git setting "git-town.auto-sync" now doesn't exist
    And local Git setting "git-town.feature-regex" now doesn't exist
    And the configuration file is now:
      """
      #:schema https://raw.githubusercontent.com/git-town/git-town/refs/heads/main/docs/git-town.schema.json

      # See https://www.git-town.com/configuration-file for details

      [branches]
      feature-regex = "user-.*"
      main = "main"

      [sync]
      auto-sync = true
      """
