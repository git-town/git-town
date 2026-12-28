Feature: clear local Git settings while migrating to a config file

  Background:
    Given a Git repo with origin
    And the main branch is "main"
    And global Git setting "git-town.auto-sync" is "true"
    And local Git setting "git-town.auto-sync" is "false"
    And local Git setting "git-town.branch-prefix" is "acme-"
    When I run "git-town init" and enter into the dialogs:
      | DIALOG                        | KEYS                                                    |
      | welcome                       | enter                                                   |
      | aliases                       | enter                                                   |
      | main branch                   | enter                                                   |
      | origin hostname               | enter                                                   |
      | forge type                    | enter                                                   |
      | enter all                     | down enter                                              |
      | perennial regex               | enter                                                   |
      | feature regex                 | enter                                                   |
      | contribution regex            | enter                                                   |
      | observed regex                | enter                                                   |
      | branch prefix                 | backspace backspace backspace backspace backspace enter |
      | new branch type               | enter                                                   |
      | unknown branch type           | enter                                                   |
      | compress strategy             | enter                                                   |
      | sync feature strategy         | enter                                                   |
      | sync perennial strategy       | enter                                                   |
      | sync prototype strategy       | enter                                                   |
      | sync upstream                 | enter                                                   |
      | auto sync                     | up up enter                                             |
      | sync tags                     | enter                                                   |
      | detached                      | enter                                                   |
      | stash                         | enter                                                   |
      | share new branches            | enter                                                   |
      | push branches                 | enter                                                   |
      | push hook                     | enter                                                   |
      | ship strategy                 | enter                                                   |
      | ship delete tracking branch   | enter                                                   |
      | ignore-uncommitted            | enter                                                   |
      | order                         | enter                                                   |
      | proposal breadcrumb           | enter                                                   |
      | proposal breadcrumb direction | enter                                                   |
      | interactive                   | enter                                                   |
      | config storage                | down enter                                              |

  Scenario: result
    Then Git Town runs the commands
      | COMMAND                                   |
      | git config --unset git-town.auto-sync     |
      | git config --unset git-town.branch-prefix |
      | git config --unset git-town.main-branch   |
    And global Git setting "git-town.auto-sync" is still "true"
    And local Git setting "git-town.auto-sync" now doesn't exist
    And local Git setting "git-town.branch-prefix" now doesn't exist
    And the configuration file is now:
      """
      #:schema https://raw.githubusercontent.com/git-town/git-town/refs/heads/main/docs/git-town.schema.json

      # See https://www.git-town.com/configuration-file for details

      interactive = true

      [branches]
      main = "main"
      order = "asc"
      unknown-type = "feature"

      [compress]
      strategy = "fixup"

      [create]
      new-branch-type = "feature"
      share-new-branches = "no"
      stash = true

      [propose]
      breadcrumb = "none"
      breadcrumb-direction = "down"

      [ship]
      delete-tracking-branch = true
      ignore-uncommitted = true
      strategy = "api"

      [sync]
      detached = false
      feature-strategy = "merge"
      perennial-strategy = "ff-only"
      prototype-strategy = "merge"
      push-branches = true
      push-hook = true
      tags = true
      upstream = true
      """
