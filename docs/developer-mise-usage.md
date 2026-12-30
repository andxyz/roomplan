# Roomplan usage

## Install

`brew install andxyz/tap/roomplan` installs `roomplan` and `roomplan_web` on a Mac with Apple silicon. The
[install guide](../README.md#install) has each step. Homebrew also installs the completions for fish, zsh and bash.

## Build

A developer builds Roomplan from the code. The build needs [mise](https://mise.jdx.dev), which installs the correct
version of Go.

```shell
mise install
mise run build
```

The build writes the program to `bin/roomplan`. Copy it to a folder on your `PATH`, for example `~/.local/bin`.
`mise run web` builds and starts the [web app](#work-on-the-code-of-the-app).

Developers also use these tasks:

| Task | Effect |
|---|---|
| `mise run test` | Run the tests |
| `mise run lint_only` | Check the format of the code and run `go vet` |
| `mise run check_wasm` | Build the plan and solver packages for `js/wasm` |
| `mise run web_lint_only` | Check the format, the lint rules and the types of the web app |
| `mise run web_test` | Run the unit tests of the web app. Some of them call `bin/roomplan`. |
| `mise run web_test_browser` | Run the browser tests on the built web app, on a phone size and on a desktop size |
| `mise run test_everything` | Run all checks of the Go code and of the web app. GitHub runs this task for each pull request. |
| `mise run dist` | Build the two archives of a release, for a Mac with Apple silicon, to `dist` |
| `mise run formula` | Write the Homebrew formula for the version in `dist` to `dist/roomplan.rb` |
| `mise run verify_solver` | Check the solver with OR-Tools CP-SAT. See [Solver verification](planning/solver-verification.md). |

[Release Roomplan](developer-releasing.md) says how to make a new version.

## Fish completion

An install with Homebrew already has the completion. For a build from the code:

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

### Rooms

Roomplan writes the rooms into the plan file that it exports. `outcome` has one list of names for each room, in room
order. An empty room is `[]`. `testdata/example-rooms.toml` is a complete example.

```toml
[[hotels]]
name = "First hotel"
outcome = [
  ["Avery", "Blake"],
  ["Casey"],
]
```

`roomplan solve` keeps these rooms, so the file always shows the rooms that you exported:

- A hotel keeps its rooms while each student of the plan has one bed in them.
- If you change the students or the rooms of a hotel, Roomplan makes new rooms for that hotel and for each later hotel.
- `--seed`, `--reroll` and the key `r` make new rooms for all hotels.

`stayed = true` in a hotel means that the stay is over. Its rooms are then final, and the rules above do not change
them. The stayed hotels are the first hotels of the plan, and each one needs its `outcome`. It can hold a student who is
not in `students`, because a student can go home after the stay.

### Drafts

`draft = true` after `schema` marks a plan that is not finished. A draft can have missing or wrong data, for example no
hotels or too few beds. `roomplan validate` accepts a draft and lists what you must still correct. `roomplan solve`
refuses it. Remove the `draft` line when the plan is complete.

## History store

Roomplan saves the rooms of each trip in the history store. The next trip then avoids the pairs of the earlier trips.
The store is one SQLite file. Roomplan uses the first of these paths:

1. The path after `--db`
2. The path in the environment variable `ROOMPLAN_DB`
3. `roomplan.db` in the folder of the plan file. `setup` and `history` use the current folder.

The name of a student must stay the same from trip to trip. Roomplan ignores the case and extra spaces, but `Sam` and
`Samuel` are two students.

`month` and `name` identify a trip. A new save of the same trip replaces its earlier rooms.

After a save, the exported plan file holds this name and month:

```toml
[saved_as]
month = "2027-01"
name = "Winter trip"
```

If you change the name or the month of the plan later, the next save renames the trip in the history store. It stops if
another trip already has the new name and month. To start another trip from an old plan file, delete `saved_as` and each
`stayed` and `outcome`.

## Commands

### `roomplan setup`

Answer questions about a trip. `setup` then writes the plan file to the current folder and shows the `solve` command for
it. This is the easiest way to make a plan file. It asks for:

1. The name and the month of the trip.
2. The students. Type the path of a CSV or text file, or type the names.
3. The hotels. Type the path of a CSV file, or type each hotel with its rooms. `10x2 1x1` is 10 rooms of 2 and 1 room
   of 1.
4. The history store, if it does not exist.

`setup` shows a problem immediately and asks again. `roomplan template` makes the CSV files.

### `roomplan solve <plan.toml>`

Put the students into the rooms of each hotel. The same plan, seed and history always give the same rooms. A hotel that
already has [rooms in the plan file](#rooms) keeps them.

```text
$ roomplan solve testdata/example.toml
Seed k7m2xq

First hotel
  Room 1 (2)    Indigo, Morgan
  Room 2 (2)    Kai, Winter
  ...
  Room 11 (1)   Quinn

Repeated pairs: none

[s] Save outcome   [r] Reroll   [e] Export plan file   [q] Quit:
```

`Room 1 (2)` is room 1, with 2 beds. A repeated pair is two students who room together again. Roomplan repeats a pair
only when it finds no better choice, and it lists each repeated pair with its hotel.

Type a letter and press Enter:

| Key | Effect |
|---|---|
| `s` | Save the rooms to the history store, then offer to export the plan file |
| `r` | Use a new seed and show the new rooms. Save nothing. |
| `e` | Write the plan file with the current seed and rooms, for example `2027-01-roomplan_k7m2xq.toml`, next to the plan file |
| `q` | Quit |

| Flag | Effect |
|---|---|
| `--seed <seed>` | Use this seed in place of the seed in the plan file |
| `--reroll` | Use a new random seed |
| `--save` | Save the outcome to the history store |
| `--export` | Write the plan file with the seed and the rooms of this outcome |
| `--format json` | Print the outcome as JSON |
| `--db <path>` | Use this file as the history store |
| `--no-history` | Do not read or write the history store |
| `--from <n>` | Keep the rooms of the hotels before hotel `n`, as `stayed = true` does |

Roomplan shows the menu only in a terminal. It prints one outcome and exits if you use `--save`, `--export` or
`--format json`, or if you send the output to a file or a program. `roomplan solve -` reads the plan from standard input.

#### Change the plan in the middle of a trip

The rooms of a finished stay must not change, because the history must hold the rooms that the students slept in. For
example, a student goes home after hotel 1:

1. Open the plan file that you exported. It has the `outcome` of each hotel.
2. Add `stayed = true` below the name of hotel 1.
3. Remove the name of the student from `students`.
4. Run `roomplan solve <plan.toml>`, save the outcome and export the plan file.

Roomplan keeps the rooms of hotel 1 and makes new rooms for hotel 2 and the later hotels.

`--from 2` does the same for one run, and you do not need step 2. If the plan file has no `outcome` for hotel 1,
`--from 2` uses the saved rooms of the history store.

### `roomplan template students|hotels`

Print a CSV template. `-o <file>` writes the template to a new file.

1. Run `roomplan template students -o students.csv`.
2. In Google Sheets, select **File > Import > Upload** and select `students.csv`.
3. Replace the example rows with your data. Keep the first row.
4. Select **File > Download > Comma-separated values (.csv)**.

| File | Format |
|---|---|
| CSV file of students | The first row has a `name` column. Roomplan ignores other columns. |
| CSV file of hotels | The first row has the columns `hotel`, `room_size` and `room_count`. A hotel has one row for each room size. |
| Text file of students | One name per line. Roomplan ignores empty lines and lines that start with `#`. |

In Excel, save the file as **CSV UTF-8**. The other CSV formats of Excel break letters such as `ë`.

### `roomplan history`

| Command | Effect |
|---|---|
| `roomplan history list` | List the saved trips with their IDs |
| `roomplan history show <id>` | Show the rooms of one saved trip |
| `roomplan history pairs [student]` | Show how many times each pair roomed together, for all students or for one student |

`<Tab>` completes the IDs and the names of the students. Each command has the flags `--db <path>` and `--format json`.

### `roomplan validate <plan.toml>`

Check a plan file and show all its problems. Each student must be in the list one time, and each hotel must have a bed
for each student. For a [draft](#drafts), the problems are not an error.

`roomplan validate -` reads the plan from standard input. `--format json` prints the plan and its problems for another
program:

```json
{
  "plan": { "schema": 1, "draft": true, "name": "Winter trip", "month": "2027-01", "seed": "k7m2xq", "students": ["Avery"], "hotels": [] },
  "problems": ["the plan has no hotels"]
}
```

The exit code is 0 for a complete plan and for a draft, and 1 for another plan with problems. The JSON is on standard
output in each of these cases. If Roomplan cannot read the file, for example because of a syntax error, it prints only
the message on standard error.

### `roomplan version`

Print the version of the program.

## Web app

The web app does the same work as `roomplan setup` and `roomplan solve` in a browser. The program `roomplan_web` holds the
full web app and its server. It needs no other program.

```text
$ roomplan_web
Roomplan is running. Press Ctrl+C to stop it.
On this computer: http://localhost:7666
History store:    /Users/sam/Library/Application Support/roomplan/roomplan.db
```

`roomplan_web` also opens the address in the browser. If Roomplan is already running, it opens the browser and stops.

| Flag | Effect |
|---|---|
| `--host <address>` | Listen on this address. The default is `127.0.0.1`, and then only this computer can open the app. |
| `--port <number>` | Listen on this port. The default is 7666. |
| `--db <path>` | Use this file as the history store |
| `--no-open` | Do not open the browser |
| `--version` | Print the version of the program |

The history store of the app is the path after `--db`, or else the path in `ROOMPLAN_DB`, or else `roomplan.db` in the
settings folder of the user, as in the example. The CLI has [another default](#history-store). Set `ROOMPLAN_DB` to use
one store for both.

### Use the app on a phone

```sh
roomplan_web --host 0.0.0.0
```

The start then also prints an address for a phone, for example `http://192.168.1.20:7666`. The phone must be on the same
network as the computer. A computer with a VPN or a virtual machine has more than one address. Try them in turn. If the
phone cannot open any address, check the firewall of the computer.

The app has no login, and with this flag each device on the network can open it. Use it on a network that you trust.

### Work with the app

The app stores no trip. **Download plan file** writes the trip to a plan file, which is the only save. It works on each
step, also for a trip that is not finished. The file is then a [draft](#drafts). To continue later, select **Open plan
file** in the menu at the top. The app and the CLI use the same files.

A reload of the page keeps the trip. If you close the tab, the changes since the last download are lost.

**Save these rooms** on the Rooms step writes the rooms to the history store, so that later trips avoid these roommates.
It makes the store when there is none. After a stay, check **We've stayed here, keep these rooms**. The app then sets
[`stayed = true`](#change-the-plan-in-the-middle-of-a-trip) for that hotel and for each hotel before it.

For the next trip of the same class, select **New trip with these students** in the menu at the top. The new rooms avoid
the pairs of each saved trip. Give the new trip its own name or month. A save under the month and name of an earlier trip
replaces that trip.

**Import a file** on the Students step and on the Hotels step reads the same files as `setup`. See
[`roomplan template`](#roomplan-template-studentshotels) for the formats.

### Where the names of the students are

| Place | Holds |
|---|---|
| The plan files that you download | The trip and its rooms. Delete the file to delete the trip. |
| The history store on the computer that runs the app | The rooms of each saved trip |
| The browser tab | The trip in work, until you close the tab |

The browser sends the trip to the app on your computer, and to no other place.

### Work on the code of the app

The pages are a SvelteKit app in `web/`, and the server is in `internal/server`. The mise tasks install the correct
versions of Node.js and pnpm. A build of `roomplan` does not need them.

| Task | Effect |
|---|---|
| `mise run web` | Build `bin/roomplan_web` and start it on port 3000, also for a phone. `PORT` sets another port. |
| `mise run web_dev` | Start the dev server on port 5173, also for other devices on the network |
| `mise run web_build` | Build the pages to `web/build`, and `bin/roomplan_web` with these pages in it |
| `mise run web_setup` | Install the packages of the app. The other tasks do this for you. |
| `mise run web_setup_browser` | Download the browser for `web_test_browser`, which also does this for you |

`web` and `web_dev` use the history store `roomplan.db` in the folder of the repository, or the path in `ROOMPLAN_DB`. After
a change to the Go code, stop `web_dev` and start it again.
