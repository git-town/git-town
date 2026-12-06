# git town status

<a type="git-town-command" />

```command-summary
git town status [-h | --help] [--json] [-p | --pending] [-v | --verbose]
```

The _status_ command indicates whether Git Town has encountered a merge conflict
and which commands you can run to continue, skip, or undo it.

## Subcommands

The [reset](status-reset.md) subcommand deletes the persisted runstate.
This is only needed if the runstate is corrupted and causes Git Town to crash.

The [show](status-show.md) subcommand displays detailed information about the
persisted runstate.

## Options

#### `-h`<br>`--help`

Display help for this command.

#### `--json`

Print one machine-readable JSON object describing the saved Git Town command:

```json
{"schema_version":1,"state":"unfinished","command":"sync","end_branch":"feature","recovery_commands":["undo","continue","skip"]}
```

Schema version 1 uses `state` values `none`, `finished`, and `unfinished`.
`command` is null when no command is saved. `end_branch` is null unless the
command is unfinished. `recovery_commands` contains advisory command names,
not authorization or a guarantee that they can run immediately. Unresolved
conflicts still prevent `continue`. A finished command lists `undo`.

Repository, configuration, and malformed saved-state errors remain failures,
not successful empty-state objects. This flag cannot be combined with
`--pending` or `--verbose`. Verbose configuration is suppressed to keep stdout
machine-readable, and obsolete Git configuration is not migrated during JSON
inspection. Default status output and `status show` remain unchanged.

#### `-p`<br>`--pending`

The `--pending` aka `-p` argument causes this command to output only the name of
the pending Git Town command if one exists.
This allows displaying a reminder to run `git town continue` into your shell
prompt when you encountered a merge conflict earlier.
See [here](../how-to/shell-prompt.md) on how to set this up

#### `-v`<br>`--verbose`

The `--verbose` aka `-v` flag prints all Git commands run under the hood to
determine the repository state.
