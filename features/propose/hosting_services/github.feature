@skipWindows
Feature: GitHub support

  Background:
    Given a Git repo with origin
    And tool "open" is installed

  Scenario Outline: normal origin
    Given the origin is "<ORIGIN>"
    And the branches
      | NAME    | TYPE    | PARENT | LOCATIONS     |
      | feature | feature | main   | local, origin |
    And the current branch is "feature"
    When I run "git-town propose"
    Then Git Town runs the commands
      | BRANCH  | COMMAND                                                                   |
      | feature | git fetch --prune --tags                                                  |
      |         | Finding proposal from feature into main ... none                          |
      |         | open https://github.com/git-town/git-town/compare/main...feature?expand=1 |

    Examples:
      | ORIGIN                                     |
      | http://github.com/git-town/git-town.git    |
      | http://github.com/git-town/git-town        |
      | https://github.com/git-town/git-town.git   |
      | https://github.com/git-town/git-town       |
      | git@github.com:git-town/git-town.git       |
      | git@github.com:git-town/git-town           |
      | ssh://git@github.com/git-town/git-town.git |
      | ssh://git@github.com/git-town/git-town     |

  Scenario Outline: origin contains path that looks like a URL
    Given the origin is "<ORIGIN>"
    And the branches
      | NAME    | TYPE    | PARENT | LOCATIONS     |
      | feature | feature | main   | local, origin |
    And the current branch is "feature"
    When I run "git-town propose"
    Then Git Town runs the commands
      | BRANCH  | COMMAND                                                                              |
      | feature | git fetch --prune --tags                                                             |
      |         | Finding proposal from feature into main ... none                                     |
      |         | open https://github.com/git-town/git-town.github.com/compare/main...feature?expand=1 |

    Examples:
      | ORIGIN                                              |
      | http://github.com/git-town/git-town.github.com.git  |
      | http://github.com/git-town/git-town.github.com      |
      | https://github.com/git-town/git-town.github.com.git |
      | https://github.com/git-town/git-town.github.com     |
      | git@github.com:git-town/git-town.github.com.git     |
      | git@github.com:git-town/git-town.github.com         |

  Scenario: URL-encodes hashtag
    Given the origin is "https://github.com/git-town/git-town"
    And the branches
      | NAME   | TYPE    | PARENT | LOCATIONS     |
      | fix-#2 | feature | main   | local, origin |
    And the current branch is "fix-#2"
    When I run "git-town propose"
    Then Git Town runs the commands
      | BRANCH | COMMAND                                                                    |
      | fix-#2 | git fetch --prune --tags                                                   |
      |        | Finding proposal from fix-#2 into main ... none                            |
      |        | open https://github.com/git-town/git-town/compare/main...fix-%232?expand=1 |

  Scenario: URL-encodes forward slashes
    Given the origin is "https://github.com/git-town/git-town"
    And the branches
      | NAME         | TYPE    | PARENT | LOCATIONS     |
      | test/feature | feature | main   | local, origin |
    And the current branch is "test/feature"
    When I run "git-town propose"
    Then Git Town runs the commands
      | BRANCH       | COMMAND                                                                          |
      | test/feature | git fetch --prune --tags                                                         |
      |              | Finding proposal from test/feature into main ... none                            |
      |              | open https://github.com/git-town/git-town/compare/main...test%2Ffeature?expand=1 |

  Scenario: configured main branch differs from the forge default branch
    Given the origin is "https://github.com/git-town/git-town"
    And the branches
      | NAME        | TYPE    | PARENT | LOCATIONS     |
      | main-legacy | main    |        | local, origin |
      | feat/x      | feature |        | local, origin |
    And the main branch is "main-legacy"
    And Git Town parent setting for branch "feat/x" is "main-legacy"
    And the perennial branches are "main"
    And the current branch is "feat/x"
    When I run "git-town propose"
    Then Git Town runs the commands
      | BRANCH | COMMAND                                                                           |
      | feat/x | git fetch --prune --tags                                                          |
      |        | Finding proposal from feat/x into main-legacy ... none                            |
      |        | open https://github.com/git-town/git-town/compare/main-legacy...feat%2Fx?expand=1 |

  Scenario Outline: fork targets the explicit upstream main branch
    Given an additional "upstream" remote with URL "<UPSTREAM>"
    And the origin is "https://github.com/contributor/git-town-fork"
    And the branches
      | NAME        | TYPE    | PARENT | LOCATIONS     |
      | main-legacy | main    |        | local, origin |
      | feat/x      | feature |        | local, origin |
    And the main branch is "main-legacy"
    And Git setting "git-town.sync-upstream" is "false"
    And Git Town parent setting for branch "feat/x" is "main-legacy"
    And the perennial branches are "main"
    And the current branch is "feat/x"
    When I run "git-town propose"
    Then Git Town runs the commands
      | BRANCH | COMMAND                                                                                                     |
      | feat/x | git fetch --prune --tags                                                                                    |
      |        | Finding proposal from feat/x into main-legacy ... none                                                      |
      |        | open https://github.com/git-town/git-town/compare/main-legacy...contributor:git-town-fork:feat%2Fx?expand=1 |

    Examples:
      | UPSTREAM                                   |
      | https://github.com/git-town/git-town.git   |
      | git@github.com:git-town/git-town.git       |
      | ssh://git@github.com/git-town/git-town.git |

  Scenario: stacked fork branches stay on the fork
    Given an additional "upstream" remote with URL "https://github.com/git-town/git-town.git"
    And the origin is "https://github.com/contributor/git-town-fork"
    And the branches
      | NAME   | TYPE    | PARENT | LOCATIONS     |
      | parent | feature | main   | local, origin |
      | child  | feature | parent | local, origin |
    And Git setting "git-town.sync-upstream" is "false"
    And the current branch is "child"
    When I run "git-town propose"
    Then Git Town runs the commands
      | BRANCH | COMMAND                                                                           |
      | child  | git fetch --prune --tags                                                          |
      |        | git checkout parent                                                               |
      | parent | git checkout child                                                                |
      |        | Finding proposal from child into parent ... none                                  |
      | child  | open https://github.com/contributor/git-town-fork/compare/parent...child?expand=1 |

  Scenario: stacked change with known parent
    Given the origin is "git@github.com:git-town/git-town.git"
    And the branches
      | NAME   | TYPE    | PARENT | LOCATIONS     |
      | parent | feature | main   | local, origin |
      | child  | feature | parent | local, origin |
    And the current branch is "child"
    When I run "git-town propose"
    Then Git Town runs the commands
      | BRANCH | COMMAND                                                                   |
      | child  | git fetch --prune --tags                                                  |
      |        | git checkout parent                                                       |
      | parent | git checkout child                                                        |
      |        | Finding proposal from child into parent ... none                          |
      | child  | open https://github.com/git-town/git-town/compare/parent...child?expand=1 |
