# git town ship

<a type="git-town-command" />

```command-summary
git town ship [<branch-name>] [--dry-run] [--enter-message] [-h | --help] [--(no)-ignore-uncommitted] [--(non)-interactive] [(-m | --message) <text>] [(-f | --message-file) <path>] [(-s | --strategy) <name>] [-p | --to-parent] [-v | --verbose]
```

_Notice: Most people don't need to use this command._
_The recommended way to merge your feature branches is to use the web UI
or merge queue of your code hosting service, as you would normally do.
`git town ship` is for edge cases like developing in
[offline mode](../preferences/offline.md) or when shipping
[stacked changes](../stacked-changes.md)._

The _ship_ command ("let's ship this feature") merges a completed feature branch
into the main branch and removes the feature branch.

The branch to ship must be in sync.
If it isn't in sync, `git town ship` will exit with an error.
When that happens, run [git town sync](sync.md) to get the branch in sync,
re-test and re-review the updated branch, and then run `git town ship` again.

To ensure that everything on your branch gets shipped,
this command verifies that your workspace contains no uncommitted changes.
You can configure this behavior using the
[ignore-uncommitted](../preferences/ignore-uncommitted.md) setting.

## Positional argument

When called without a positional argument,
the _ship_ command ships the current branch.

When called with a positional argument, it ships the branch with the given name.

## Options

#### `--dry-run`

Use the `--dry-run` flag to test-drive this command.
It prints the Git commands that would be run but doesn't execute them.

#### `--enter-message`

When shipping via the [api ship-strategy](../preferences/ship-strategy.md),
`git town ship` merges the proposal using the commit message
that your forge generates.
Use this flag to enter the squash commit message yourself instead,
overriding the [ship-enter-message](../preferences/ship-enter-message.md)
setting for this call.

#### `-h`<br>`--help`

Display help for this command.

#### `--ignore-uncommitted`<br>`--no-ignore-uncommitted`

Overrides the [ignore-uncommitted](../preferences/ignore-uncommitted.md) setting
for this call.

#### `--interactive`<br>`--non-interactive`

Enables or disables [interactive](../preferences/interactive.md) dialogs.

#### `-m <text>`<br>`--message <text>`

Similar to `git commit`,
the `--message <message>` aka `-m` parameter allows specifying the commit
message via the CLI.

#### `-f <path>`<br>`--message-file <path>`

The `--message-file` aka `-f` flag uses the content of the given file
for the commit message.
The filename `-` reads the commit message from STDIN.

#### `-s <name>`<br>`--strategy <name>`

Overrides the configured [ship-strategy](../preferences/ship-strategy.md).

#### `-p`<br>`--to-parent`

The _ship_ command ships only direct children of the main branch.
To ship a child branch, you need to first ship
or [delete](delete.md) all its ancestor branches.
If you really want to ship into a non-perennial branch,
you can override the protection against
that with the `--to-parent` aka `-p` option.

#### `-v`<br>`--verbose`

The `--verbose` aka `-v` flag prints all Git commands run under the hood to
determine the repository state.

## Configuration

The configured [ship-strategy](../preferences/ship-strategy.md) determines how
the _ship_ command merges branches.
When shipping [stacked changes](../stacked-changes.md), use the
[fast-forward ship strategy](../preferences/ship-strategy.md#fast-forward) to
avoid empty merge conflicts.

The [squash-merge ship strategy](../preferences/ship-strategy.md#squash-merge)
replaces the shipped commits with a single new commit.
If you use the
[rebase sync strategy](../preferences/sync-feature-strategy.md#rebase), _ship_
therefore removes the shipped commits from the descendents of the shipped
branch.
It doesn't change descendents that are active in another worktree
or have diverged from their tracking branch, and the branches below them.

If you have configured the API tokens
for [GitHub](../preferences/github-token.md),
[GitLab](../preferences/gitlab-token.md),
[Gitea](../preferences/gitea-token.md),
[Bitbucket](../preferences/bitbucket-api-token.md),
or [Forgejo](../preferences/forgejo-token.md)
and the branch to be shipped has an open proposal,
this command merges the proposal for the current branch.
By default it merges using the commit message that your forge generates.
To enter the squash commit message yourself,
use the `--enter-message` flag
or enable the [ship-enter-message](../preferences/ship-enter-message.md)
setting.

If your forge automatically deletes shipped branches, for example
[GitHub's feature to automatically delete head branches](https://help.github.com/en/github/administering-a-repository/managing-the-automatic-deletion-of-branches),
you can
[disable deleting remote branches](../preferences/ship-delete-tracking-branch.md).

## See also

<!-- keep-sorted start -->

- [propose](propose.md) creates a pull request for the current branch
- [repo](repo.md) opens the website of your forge in the browser,
  so that you can ship branches there

<!-- keep-sorted end -->
