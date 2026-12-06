# compress-strategy

This setting defines how [git town compress](../commands/compress.md) composes
the commit message of the compressed commit.

## options

### fixup

The `fixup` strategy uses the commit message of the first commit on the branch
and discards the commit messages of the other commits.
This is the default and matches the traditional behavior of `git town compress`.

### squash

The `squash` strategy combines the commit messages of the compressed non-merge
commits in their original order, with an empty line between them.
It preserves the messages verbatim, including comment lines.
If the compressed range contains only merge commits,
it uses the merge commit messages instead of producing an empty message.
A `--message` flag overrides this configured strategy for that run.

### config file

Set the compress strategy in the [config file](../configuration-file.md):

```toml
[compress]
strategy = "fixup"
```

### Git metadata

To manually configure the compress strategy in Git metadata, run:

```wrap
git config [--global] git-town.compress-strategy <fixup|squash>
```

The optional `--global` flag applies this setting to all Git repositories on
your machine.
Without it, the setting applies only to the current repository.

## environment variable

You can configure the compress strategy by setting the
`GIT_TOWN_COMPRESS_STRATEGY` environment variable.
