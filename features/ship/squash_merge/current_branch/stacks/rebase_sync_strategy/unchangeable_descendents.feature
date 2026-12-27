Feature: shipping does not change descendents that Git Town cannot safely rebase

  Background:
    Given a Git repo with origin
    And the branches
      | NAME   | TYPE    | PARENT | LOCATIONS     |
      | parent | feature | main   | local, origin |
    And the commits
      | BRANCH | LOCATION      | MESSAGE       |
      | parent | local, origin | parent commit |
    And the branches
      | NAME     | TYPE     | PARENT | LOCATIONS     |
      | diverged | feature  | parent | local, origin |
      | observed | observed | parent | local, origin |
      | worktree | feature  | parent | local, origin |
    And the commits
      | BRANCH   | LOCATION      | MESSAGE         |
      | diverged | local         | local commit    |
      | diverged | origin        | origin commit   |
      | observed | local, origin | observed commit |
      | worktree | local, origin | worktree commit |
    And the branches
      | NAME       | TYPE    | PARENT   | LOCATIONS     |
      | grandchild | feature | worktree | local, origin |
    And Git setting "git-town.ship-strategy" is "squash-merge"
    And Git setting "git-town.sync-feature-strategy" is "rebase"
    And the current branch is "parent"
    And branch "worktree" is active in another worktree
    When I run "git-town ship -m 'parent done'"

  Scenario: result
    Then Git Town runs the commands
      | BRANCH | COMMAND                        |
      | parent | git fetch --prune --tags       |
      |        | git checkout main              |
      | main   | git merge --squash --ff parent |
      |        | git commit -m "parent done"    |
      |        | git push                       |
      |        | git push origin :parent        |
      |        | git branch -D parent           |
    And this lineage exists now
      """
      main
        diverged
        observed
        worktree
          grandchild
      """
