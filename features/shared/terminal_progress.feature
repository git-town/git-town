@skipWindows
Feature: report command progress in the terminal

  Background:
    Given a Git repo with origin
    And the branches
      | NAME     | TYPE    | PARENT | LOCATIONS |
      | branch-1 | feature | main   | local     |
      | branch-2 | feature | main   | local     |
    And the current branch is "branch-2"

  Scenario: success
    When I run "env TERM=xterm WT_SESSION=1 git-town walk --all echo hello" in a pseudo-terminal
    Then Git Town reports progress 1 time in the terminal

  Scenario: failure and continue
    When I run "env TERM=xterm WT_SESSION=1 sh -c 'git-town walk --all -- test -f ../marker; touch ../marker; git-town continue'" in a pseudo-terminal
    Then Git Town prints:
      """
      Branch walk done.
      """
    And Git Town reports progress 2 times in the terminal

  Scenario Outline: no progress
    When I run "env <ENV> git-town walk --all <FLAGS> echo hello" in a <TERMINAL>
    Then Git Town reports progress 0 times in the terminal

    Examples:
      | ENV                                                                                                             | FLAGS             | TERMINAL        |
      | -u WT_SESSION -u ConEmuANSI -u PTYXIS_VERSION -u KONSOLE_VERSION TERM=xterm TERM_PROGRAM=unknown TERM_FEATURES= |                   | pseudo-terminal |
      | TERM=xterm WT_SESSION=1 GIT_TOWN_INTERACTIVE=true                                                               |                   | non-TTY shell   |
      | TERM=xterm WT_SESSION=1                                                                                         | --non-interactive | pseudo-terminal |
