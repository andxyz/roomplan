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
| `mise run check_wasm` | Build the plan and solver packages for `js/wasm` |

## Fish completion

```shell
roomplan completion fish > ~/.config/fish/completions/roomplan.fish
```

Open a new shell. Then `roomplan <Tab>` shows the commands. `roomplan completion --help` lists the other shells.

## Plan file

A plan file describes one trip: the students, and the rooms of each hotel in trip order. `testdata/example.toml` is a
complete example.

```toml
schema = 1
name = "Winter trip"
month = "2027-01"
seed = "k7m2xq"
students = [
  "Avery",
  "Blake",
  "Casey",
]

[[hotels]]
name = "First hotel"

[[hotels.rooms]]
size = 2
count = 1

[[hotels.rooms]]
size = 1
count = 1
```

This hotel has 1 room for 2 students and 1 room for 1 student. The seed sets the random choices. It has 6 characters
from `a-z` and `0-9`.

## Commands

### `roomplan validate <plan.toml>`

Check a plan file and show all its problems. Each student must be in the list one time, and each hotel must have a bed
for each student.

### `roomplan version`

Print the version of the program.
