@messyoutput
Feature: migrate existing configuration in Git metadata to a config file via the short path

  Background:
    Given a Git repo with origin
    And the main branch is "main"
    And local Git setting "git-town.auto-sync" is "false"
    And local Git setting "git-town.branch-prefix" is "acme-"
    And local Git setting "git-town.dev-remote" is "fork"
    And local Git setting "git-town.forge-type" is "github"
    And local Git setting "git-town.github-connector" is "api"
    And local Git setting "git-town.hosting-origin-hostname" is "github.example.com"
    And local Git setting "git-town.interactive" is "true"
    And local Git setting "git-town.order" is "desc"
    And local Git setting "git-town.push-hook" is "false"
    And local Git setting "git-town.ship-strategy" is "squash-merge"
    And local Git setting "git-town.stash" is "false"
    And local Git setting "git-town.sync-feature-strategy" is "rebase"
    When I run "git-town init" and enter into the dialogs:
      | DIALOG           | KEYS       |
      | welcome          | enter      |
      | aliases          | enter      |
      | main branch      | enter      |
      | dev-remote       | enter      |
      | origin hostname  | enter      |
      | forge type       | enter      |
      | github connector | enter      |
      | github token     | enter      |
      | enter all        | enter      |
      | config storage   | down enter |

  Scenario: result
    Then Git Town runs the commands
      | COMMAND                                             |
      | git config --unset git-town.auto-sync               |
      | git config --unset git-town.branch-prefix           |
      | git config --unset git-town.dev-remote              |
      | git config --unset git-town.forge-type              |
      | git config --unset git-town.github-connector        |
      | git config --unset git-town.hosting-origin-hostname |
      | git config --unset git-town.interactive             |
      | git config --unset git-town.main-branch             |
      | git config --unset git-town.order                   |
      | git config --unset git-town.push-hook               |
      | git config --unset git-town.ship-strategy           |
      | git config --unset git-town.stash                   |
      | git config --unset git-town.sync-feature-strategy   |
    And local Git setting "git-town.auto-sync" now doesn't exist
    And local Git setting "git-town.branch-prefix" now doesn't exist
    And local Git setting "git-town.interactive" now doesn't exist
    And local Git setting "git-town.order" now doesn't exist
    And local Git setting "git-town.push-hook" now doesn't exist
    And local Git setting "git-town.ship-strategy" now doesn't exist
    And local Git setting "git-town.stash" now doesn't exist
    And local Git setting "git-town.sync-feature-strategy" now doesn't exist
    And the configuration file is now:
      """
      #:schema https://raw.githubusercontent.com/git-town/git-town/refs/heads/main/docs/git-town.schema.json

      # See https://www.git-town.com/configuration-file for details

      interactive = true

      [branches]
      main = "main"
      order = "desc"

      [create]
      branch-prefix = "acme-"
      stash = false

      [hosting]
      dev-remote = "fork"
      forge-type = "github"
      github-connector = "api"
      origin-hostname = "github.example.com"

      [ship]
      strategy = "squash-merge"

      [sync]
      auto-sync = false
      feature-strategy = "rebase"
      push-hook = false
      """
    And the main branch is now not set
