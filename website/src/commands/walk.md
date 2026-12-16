# git town walk

<a type="git-town-command" />

```command-summary
git town walk [<command and arguments>] [-a | --all] [--amend] [--dry-run] [-h | --help] [--(non)-interactive] [-s | --stack] [-v | --verbose]
```

The _walk_ command ("walking the branch hierarchy") runs a given command
for all feature branches in your current stack or the entire repo.
Git Town checks out each branch, executes the command,
and then moves to the next branch.
By default, `git town walk` stops if the command fails
or leaves uncommitted changes behind so you can fix the problem
or commit the changes before continuing.

- use [git town continue](continue.md) to retry the failed step on the current
  branch
- use [git town skip](skip.md) to move on to the next branch
- use [git town undo](undo.md) to abort the iteration and undo all changes made
- use [git town status reset](status-reset.md) to abort the iteration
  and keep all changes made

If no shell command is provided,
drops you into an interactive shell for each branch.
You can manually run any shell commands,
then proceed to the next branch with [git town continue](continue.md)

## Examples

Consider this stack:

```sh
main
 \
  branch-1
   \
*   branch-2
     \
      branch-3
```

Running `git town walk --stack make lint` produces this output:

```bash
[branch-1] make lint
# ... output of "make lint" for branch-1

[branch-2] make lint
# ... output of "make lint" for branch-2

[branch-3] make lint
# ... output of "make lint" for branch-3
```

To apply formatting changes and amend the affected commits,
run `git town walk --stack --amend -- gofmt -w .`.

## Options

#### `-a`<br>`--all`

Iterate through all local branches.

#### `--amend`

Stage the changes left by a successful command
and amend the tip commit on each affected branch.
This rewrites local history while preserving the commit messages.
Branches where the command leaves no changes keep their original tip commits.
The command skips observed and contribution branches.
Other eligible branches in the stack are still visited.
See [branch types](../branch-types.md) for their ownership rules.

Git Town amends each visited tip independently.
In a stack, a child branch keeps its original parent commit after
that parent branch's tip is amended.
Repair the ancestry separately
if the child branch needs to contain the new parent tip.

This option requires a command that leaves the branch checked out.
If an amendment fails, for example because of a Git hook,
fix the problem and run [git town continue](continue.md) to retry the amendment
on that branch.
To [skip](skip.md) the interrupted amendment, save any changes you want to keep
and leave the index and worktree clean before running `git town skip`.
If checkout of the next branch fails, save your changes and leave the index and
worktree clean before running [git town undo](undo.md).

Git Town stops before running the command if uncommitted changes remain
after stashing or checking out a branch,
such as when a submodule points to a commit different from the one recorded by
the branch.
Save any existing changes and update submodules to their recorded commits
before continuing.

#### `--dry-run`

Preview the walk without executing the supplied command.
With `--amend`, the preview omits `git add .` and `git commit --amend --no-edit`
because those commands depend on changes left by the supplied command.

#### `-h`<br>`--help`

Display help for this command.

#### `--interactive`<br>`--non-interactive`

Enables or disables [interactive](../preferences/interactive.md) dialogs.

#### `-s`<br>`--stack`

Iterate through all branches of the stack that the current branch belongs to.

#### `-v`<br>`--verbose`

Print all Git commands executed under the hood to determine the repository
state.

## See also

<!-- keep-sorted start -->

- [branch](branch.md) displays the branch hierarchy
  and highlights the currently checked out branch in it
- [switch](switch.md) displays the branch hierarchy
  and lets you select a branch to switch to

<!-- keep-sorted end -->
