@skipWindows
Feature: open the repository homepage with color.ui set to always

  Scenario:
    Given a Git repo with origin
    And the origin is "https://github.com/git-town/git-town.git"
    And Git setting "color.ui" is "always"
    And tool "open" is installed
    When I run "git-town repo"
    Then Git Town runs the commands
      | BRANCH | TYPE     | COMMAND                                   |
      | main   | frontend | open https://github.com/git-town/git-town |
