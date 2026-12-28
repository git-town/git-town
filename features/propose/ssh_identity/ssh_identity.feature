@skipWindows
Feature: use a SSH identity

  Scenario Outline: ssh identity
    Given a Git repo with origin
    And the origin is "git@my-ssh-identity:git-town/git-town.git"
    And the branches
      | NAME    | TYPE    | PARENT | LOCATIONS     |
      | feature | feature | main   | local, origin |
    And Git setting "git-town.hosting-origin-hostname" is "<ORIGIN_HOSTNAME>"
    And the current branch is "feature"
    And tool "open" is installed
    When I run "git-town propose"
    Then Git Town runs the commands
      | BRANCH  | COMMAND                                          |
      | feature | git fetch --prune --tags                         |
      |         | Finding proposal from feature into main ... none |
      |         | open <PROPOSAL_URL>                              |

    Examples:
      | ORIGIN_HOSTNAME | PROPOSAL_URL                                                                                                                             |
      | bitbucket.org   | https://bitbucket.org/git-town/git-town/pull-requests/new?source=feature&dest=git-town%2Fgit-town%3Amain                                 |
      | github.com      | https://github.com/git-town/git-town/compare/main...feature?expand=1                                                                     |
      | gitlab.com      | https://gitlab.com/git-town/git-town/-/merge_requests/new?merge_request%5Bsource_branch%5D=feature&merge_request%5Btarget_branch%5D=main |

  Scenario Outline: fork with an SSH identity targets the explicit upstream main branch
    Given a Git repo with origin
    And an additional "upstream" remote with URL "<UPSTREAM>"
    And the origin is "git@my-ssh-identity:contributor/git-town-fork.git"
    And the branches
      | NAME        | TYPE    | PARENT | LOCATIONS     |
      | main-legacy | main    |        | local, origin |
      | feat/x      | feature |        | local, origin |
    And the main branch is "main-legacy"
    And Git setting "git-town.hosting-origin-hostname" is "github.com"
    And Git setting "git-town.sync-upstream" is "false"
    And Git Town parent setting for branch "feat/x" is "main-legacy"
    And the perennial branches are "main"
    And the current branch is "feat/x"
    And tool "open" is installed
    When I run "git-town propose"
    Then Git Town runs the commands
      | BRANCH | COMMAND                                                |
      | feat/x | git fetch --prune --tags                               |
      |        | Finding proposal from feat/x into main-legacy ... none |
      |        | open <PROPOSAL_URL>                                    |

    Examples:
      | UPSTREAM                                        | PROPOSAL_URL                                                                                           |
      | git@my-ssh-identity:git-town/git-town.git       | https://github.com/git-town/git-town/compare/main-legacy...contributor:git-town-fork:feat%2Fx?expand=1 |
      | ssh://git@my-ssh-identity/git-town/git-town.git | https://github.com/git-town/git-town/compare/main-legacy...contributor:git-town-fork:feat%2Fx?expand=1 |
      | https://github.com/git-town/git-town.git        | https://github.com/git-town/git-town/compare/main-legacy...contributor:git-town-fork:feat%2Fx?expand=1 |
      | git@gitlab.com:git-town/git-town.git            | https://github.com/contributor/git-town-fork/compare/main-legacy...feat%2Fx?expand=1                   |

  Scenario: stacked fork branches with a shared SSH identity stay on the fork
    Given a Git repo with origin
    And an additional "upstream" remote with URL "git@my-ssh-identity:git-town/git-town.git"
    And the origin is "git@my-ssh-identity:contributor/git-town-fork.git"
    And the branches
      | NAME   | TYPE    | PARENT | LOCATIONS     |
      | parent | feature | main   | local, origin |
      | child  | feature | parent | local, origin |
    And Git setting "git-town.hosting-origin-hostname" is "github.com"
    And Git setting "git-town.sync-upstream" is "false"
    And the current branch is "child"
    And tool "open" is installed
    When I run "git-town propose"
    Then Git Town runs the commands
      | BRANCH | COMMAND                                                                           |
      | child  | git fetch --prune --tags                                                          |
      |        | git checkout parent                                                               |
      | parent | git checkout child                                                                |
      |        | Finding proposal from child into parent ... none                                  |
      | child  | open https://github.com/contributor/git-town-fork/compare/parent...child?expand=1 |
