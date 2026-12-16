# git town undo

<a type="git-town-command" />

```command-summary
git town undo [-f | --force] [-h | --help] [--(non)-interactive] [-v | --verbose]
```

The _undo_ command reverts the last fully executed Git Town command.
It performs the opposite activities that the last command did
and leaves your repository in the state it was
before you ran the problematic command.

## Options

#### `-f`<br>`--force`

By default, undo only reverts changes made by Git Town and refuses to run
if you have made additional changes since then.
Use this flag to undo anyway.

After an interrupted `walk --amend` command, save any edits before undoing.
Once the branch command has started, `undo --force` discards staged, unstaged,
and untracked files, including changes you made after the failure.

#### `-h`<br>`--help`

Display help for this command.

#### `--interactive`<br>`--non-interactive`

Enables or disables [interactive](../preferences/interactive.md) dialogs.

#### `-v`<br>`--verbose`

The `--verbose` aka `-v` flag prints all Git commands run under the hood to
determine the repository state.

## See also

<!-- keep-sorted start -->

- [continue](continue.md) continues the currently suspended Git Town command
  after you have resolved the conflicting changes
- [skip](skip.md) ignores all remaining merge conflicts on the current branch
  and then continues the currently suspended Git Town command

<!-- keep-sorted end -->
