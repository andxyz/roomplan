# Roomplan usage

## Build

The build needs [mise](https://mise.jdx.dev), which installs the correct version of Go.

```shell
mise install
mise run build
```

The build writes the program to `bin/roomplan`. Copy it to a folder on your `PATH`, for example `~/.local/bin`.

Developers also use these tasks:

| Task | Effect |
|---|---|
| `mise run test` | Run the tests |
| `mise run lint_only` | Check the format of the code and run `go vet` |

## Fish completion

```shell
roomplan completion fish > ~/.config/fish/completions/roomplan.fish
```

Open a new shell. Then `roomplan <Tab>` shows the commands. `roomplan completion --help` lists the other shells.

## Commands

### `roomplan version`

Print the version of the program.
