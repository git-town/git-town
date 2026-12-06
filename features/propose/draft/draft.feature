@skipWindows
Feature: create draft proposals

  Background:
    Given a Git repo with origin
    And the branches
      | NAME    | TYPE    | PARENT | LOCATIONS     |
      | feature | feature | main   | local, origin |
    And the current branch is "feature"
    And tool "open" is installed

  Scenario: Azure DevOps cannot preselect draft status
    Given the origin is "git@ssh.dev.azure.com:v3/git-town/git-town/git-town.git"
    When I run "git-town propose --draft --no-browser"
    Then Git Town runs the commands
      | BRANCH  | COMMAND                  |
      | feature | git fetch --prune --tags |
    And Git Town prints:
      """
      Git Town cannot preselect draft status in this proposal form.
      Please open in a browser: https://dev.azure.com/git-town/git-town/_git/git-town/pullrequestcreate?sourceRef=feature&targetRef=main
      """

  Scenario: Bitbucket Data Center cannot preselect draft status
    Given the origin is "git@self-hosted:git-town/git-town.git"
    And Git setting "git-town.forge-type" is "bitbucket-datacenter"
    When I run "git-town propose --draft"
    Then Git Town runs the commands
      | BRANCH  | COMMAND                                                                                                               |
      | feature | git fetch --prune --tags                                                                                              |
      |         | Finding proposal from feature into main ... none                                                                      |
      |         | open https://self-hosted/projects/git-town/repos/git-town/pull-requests?create&sourceBranch=feature&targetBranch=main |
    And Git Town prints:
      """
      Git Town cannot preselect draft status in this proposal form.
      """

  Scenario Outline: forges that cannot preselect draft status
    Given the origin is "<ORIGIN>"
    When I run "git-town propose --draft"
    Then Git Town runs the commands
      | BRANCH  | COMMAND                                          |
      | feature | git fetch --prune --tags                         |
      |         | Finding proposal from feature into main ... none |
      |         | open <PROPOSAL_URL>                              |
    And Git Town prints:
      """
      Git Town cannot preselect draft status in this proposal form.
      """

    Examples:
      | ORIGIN                                      | PROPOSAL_URL                                                                                             |
      | https://bitbucket.org/git-town/git-town.git | https://bitbucket.org/git-town/git-town/pull-requests/new?source=feature&dest=git-town%2Fgit-town%3Amain |
      | git@codeberg.org:git-town/git-town.git      | https://codeberg.org/git-town/git-town/compare/main...feature                                            |
      | git@github.com:git-town/git-town.git        | https://github.com/git-town/git-town/compare/feature?expand=1                                            |

  Scenario Outline: forges that prefix draft proposal titles
    Given the origin is "<ORIGIN>"
    When I run "git-town propose --draft --title=my_title"
    Then Git Town runs the commands
      | BRANCH  | COMMAND                                          |
      | feature | git fetch --prune --tags                         |
      |         | Finding proposal from feature into main ... none |
      |         | open <PROPOSAL_URL>                              |

    Examples:
      | ORIGIN                               | PROPOSAL_URL                                                                                                                                                                        |
      | git@gitea.com:git-town/git-town.git  | https://gitea.com/git-town/git-town/compare/main...feature?title=WIP%3A+my_title                                                                                                    |
      | git@gitlab.com:git-town/git-town.git | https://gitlab.com/git-town/git-town/-/merge_requests/new?merge_request%5Bsource_branch%5D=feature&merge_request%5Btarget_branch%5D=main&merge_request%5Btitle%5D=Draft%3A+my_title |
