# git town completions

<a type="git-town-command" />

```command-summary
git town completions (bash|fish|nushell|powershell|zsh) [-h | --help] [--no-descriptions]
```

The _completions_ command outputs shell scripts that enable auto-completion
for Git Town in Bash, Fish, Nushell, PowerShell, or Zsh.
When set up, typing `git town <tab key>` in your terminal will auto-complete
subcommands.

### Bash

To load autocompletion for Bash, run this command:

```sh
source <(git town completions bash)
```

To load completions for each session, add the above line to your `.bashrc`.

### Fish

To load autocompletions for Fish, run this command:

```sh
git town completions fish | source
```

To load completions for each session,
add the above line to your `~/.config/fish/config.fish`.

### Nushell

To install autocompletions for Nushell, save them into a file:

```nu
git town completions nushell | save --force ($nu.default-config-dir | path join "git-town-completions.nu")
```

Then add this line to your `config.nu` file:

```nu
use ($nu.default-config-dir | path join "git-town-completions.nu") *
```

The generated file doesn't update itself.
Run the first command again after updating Git Town.

### PowerShell

To install autocompletions for PowerShell, run this command:

```sh
git town completions powershell | Out-String | Invoke-Expression
```

To load completions for each session,
add the above line to your PowerShell profile.

### Zsh

To load autocompletions for Zsh, run this command:

```sh
source <(git town completions zsh)
```

To load completions for each session, add the above line to your `.zshrc`.

To fix the error message `command not found: compdef`, run

```zsh
autoload -Uz compinit
```

## Options

#### `-h`<br>`--help`

Display help for this command.

#### `--no-descriptions`

The `--no-descriptions` flag outputs shorter completions without descriptions of
arguments.
