# Roomplan implementation plan

`roomplan` is a command-line tool for a teacher who travels with students. It puts the students into the rooms of each
hotel on a trip. It keeps a history of who roomed with whom, and it repeats a pair only when the rooms leave no better
choice.

This plan covers the command-line tool. The last section shows how the later SvelteKit app connects to it.

## Problem

A plan has a list of students and an ordered list of hotels. Each hotel has rooms of given sizes. For each hotel, the
solver puts each student into one room.

The brief calls this the knapsack problem. The standard name is the
[social golfer problem](https://en.wikipedia.org/wiki/Social_golfer_problem), and this plan uses that name.
[Kirkman's schoolgirl problem](https://en.wikipedia.org/wiki/Kirkman%27s_schoolgirl_problem) is an early case of it.
Our variant differs in two ways. The room sizes change from hotel to hotel, and the solver can repeat a pair at a cost.

The example from the brief is the main test fixture:

| Hotel | Rooms | Beds |
|---|---|---|
| First hotel | 10 rooms of 2, 1 room of 1 | 21 |
| Second hotel | 6 rooms of 2, 3 rooms of 3 | 21 |
| Third hotel | 7 rooms of 3 | 21 |

It has 21 students.

## Dependencies

| Library | Version | Imported by | Reason |
|---|---|---|---|
| `github.com/spf13/cobra` | v1.10.2 | `internal/cli` | Commands, flags and the fish completion script |
| `github.com/BurntSushi/toml` | v1.6.0 | `internal/plan` | Go has no TOML package in its standard library |
| `modernc.org/sqlite` | v1.64.0 | `internal/store` | SQLite driver in pure Go, so a build needs no cgo and no C compiler |

All other code uses the standard library only, and the tests use the `testing` package only. One package imports each
library, so a later change of library touches one package.

The module path is `github.com/andxyz/roomplan`, on Go 1.27.

## Package layout

```text
cmd/roomplan/       main package, calls internal/cli
internal/cli/       cobra commands, flags and completion
internal/plan/      plan type, validation, TOML read and write, seed IDs, file name
internal/solver/    the solver, with no access to files, the database or the terminal
internal/store/     SQLite history store
internal/roster/    import of students and hotels from text and CSV, CSV templates
internal/prompt/    questions and answers on an io.Reader and an io.Writer
```

`internal/solver` and `internal/plan` must build for `js/wasm`. The mise task `check_wasm` builds them for that target.

## Plan file

```toml
# roomplan plan file. Edit the students and the rooms, then run: roomplan solve <file>
schema = 1
name = "Winter trip"
month = "2027-01"
seed = "k7m2xq"
students = [
  "Avery Example",
  "Blake Example",
  "Casey Example",
]

[[hotels]]
name = "First hotel"

[[hotels.rooms]]
size = 2
count = 10

[[hotels.rooms]]
size = 1
count = 1

[[hotels]]
name = "Second hotel"

[[hotels.rooms]]
size = 2
count = 6

[[hotels.rooms]]
size = 3
count = 3
```

| Key | Type | Meaning |
|---|---|---|
| `schema` | integer | Version of the file format. It is 1. |
| `draft` | boolean | Optional. `true` when the plan is not finished. |
| `name` | string | Name of the trip. With `month`, it identifies the plan in the history store. |
| `month` | string | Month of the trip as `YYYY-MM`. |
| `seed` | string | Seed for the solver. |
| `students` | array of strings | One name per student. |
| `saved_as` | table | Optional. The `month` and `name` under which the history store has this plan. |
| `hotels` | array of tables | The hotels in trip order. Each has a `name` and a list of `rooms`. |
| `hotels.stayed` | boolean | Optional. `true` when the stay is over. The rooms of the hotel are then final. |
| `hotels.outcome` | array of arrays of strings | Optional. The names in each room, in room order. An empty room is `[]`. |
| `hotels.rooms` | array of tables | `count` rooms with `size` beds each. |

The file name is `<month>-roomplan_<seed>.toml`, for example `2027-01-roomplan_k7m2xq.toml`.

A seed has 6 characters from `a-z` and `0-9`. Roomplan makes a new seed with `crypto/rand`. A new seed does not use
`i`, `l`, `o` or `u`, so a person can read it aloud. A user can also type a seed.

Roomplan writes one student per line and one room per line, so a person can edit the lists. A `toml.Marshaler` on each
list type does this. The `BurntSushi/toml` encoder by default writes an array on one line.

Validation reports all problems of a file in one pass. The rules are:

- `schema` is 1.
- `name` is not empty, because it identifies the plan in the history store.
- `month` has the form `YYYY-MM`.
- `seed` has 6 characters from `a-z` and `0-9`.
- The plan has one student or more, and one hotel or more.
- Student names are unique. The comparison ignores case and extra spaces.
- Hotel names are unique in the plan.
- Each student and each hotel has a name.
- `size` and `count` are 1 or more.
- Each hotel has at least as many beds as the plan has students. More beds than students is valid. This rule does not
  apply to a stayed hotel.
- The stayed hotels are the first hotels. Each one has an `outcome` with one list for each room, and no list is longer
  than its room.
- The file has no unknown key. A typing error such as `student = [...]` is then an error, and not an empty list.

A plan with `draft = true` must have correct TOML, known keys and correct types. The other rules do not apply until the
plan is complete. `solve` refuses a draft.

### Rooms that `solve` keeps

1. A stayed hotel keeps its rooms.
2. After the stayed hotels, a hotel keeps its rooms while its `outcome` puts each student of the plan into one bed and
   holds no other name.
3. From the first hotel where this is not so, the solver makes new rooms for that hotel and for each later hotel. A later
   hotel avoids the pairs of the hotels before it, so its old rooms are out of date too.
4. With a new seed (`--seed`, `--reroll` or the key `r`), only the stayed hotels keep their rooms.
5. `--from n` marks the hotels before `n` as stayed. If the plan file has no rooms for them, they come from the history
   store.

## Solver

`solver.Solve` takes the plan and the pair history. It returns the rooms of each hotel and the repeated pairs. It
reads no file and no clock, so the same input always gives the same outcome.

### Method

The solver handles one hotel at a time, in plan order. It never goes back to an earlier hotel, because the rooms of an
accepted hotel are final. Only a fresh start of the full trip can change them.

The method for one hotel is iterated local search:

1. Make one slot per bed. If the hotel has more beds than students, the extra slots stay empty.
2. Shuffle the students over the slots.
3. For each two slots in different rooms, swap the two students if the swap lowers the cost. Repeat this step until no
   swap lowers the cost.
4. Keep these rooms if their cost is not higher than the lowest cost so far.
5. Make 3 random swaps in the best rooms so far, and go to step 3. Stop after 1,000 tries, or early at cost 0.
6. Add the pairs of this hotel to the history. Then solve the next hotel.

The cost counts repeated pairs. For each two students in one room who roomed together `h` times before, the cost
grows by `h²`. A second stay together costs 1, and a third stay costs 4. So the solver repeats many different pairs
once before it puts one pair together a third time.

With the same students, seed and history, a change to hotel 3 does not change the outcomes of hotels 1 and 2.

### Same seed, same outcome

- Each hotel has its own random number generator: `ChaCha8` from `math/rand/v2`. Its seed is the SHA-256 hash of the
  plan seed and the position of the hotel.
- The [Go blog post on `math/rand/v2`](https://go.dev/blog/randv2) says that the value stream of the `rand.Rand` API
  is locked in. A new Go version then gives the same outcome.
- The solver sorts the students by name before the search. The order of the names in the file has no effect.
- The search stops on a fixed count of tries and has no time limit. A slow computer gives the same outcome.
- The search uses no goroutines and does not range over a map.
- `solver.Version` is a constant. A test holds the outcomes of a small plan. If a change alters an outcome, that test
  fails, and the developer then raises `solver.Version` and updates the test. The history store saves the version with
  each outcome.

### Limits

- The solver does not prove that a repeat is necessary. It reports the lowest cost that it found, and it lists each
  repeated pair. The user can then reroll. [Solver verification](solver-verification.md) shows how often the solver
  misses the minimum.
- When a hotel has more beds than students, the solver leaves beds empty where the cost is lowest. It has no rule
  for which room gets an empty bed.
- The solver has no rule to keep groups of students apart, for example by gender, because the brief does not ask for
  one. A user makes one plan for each group.

### Prototype results

A throwaway prototype gave these results on Go 1.27.5. It shuffled all students again for each try:

| Case | Result |
|---|---|
| The example: 21 students, 3 hotels | No repeated pair, in less than 1 ms |
| 21 students, 10 hotels with 7 rooms of 3 | No repeated pair in hotels 1 to 7. Repeats start at hotel 8. |
| 4 students, 4 hotels with 2 rooms of 2 | Hotel 4 repeats 2 pairs. Only 3 pairings exist, so no method can do better. |
| 40 students, 6 hotels with 10 rooms of 4 | No repeated pair, in less than 1 ms |

In the second case, each student meets 2 new students per hotel and has 20 others to meet. So 10 hotels is the limit
for any method.

Simulated annealing gave no better results and took more than 10 times as long. The solver does not use it.

## History store

The history store is one SQLite file. Its default path is `roomplan.db` in the folder of the plan file. The `--db` flag
or the `ROOMPLAN_DB` environment variable sets a different path.

| Table | Columns | Holds |
|---|---|---|
| `student` | `id`, `name`, `name_key` | One row per student. `name_key` is the name in lower case without extra spaces, and it is unique. |
| `outcome` | `id`, `plan_month`, `plan_name`, `seed`, `solver_version`, `saved_at` | One saved outcome per plan |
| `hotel` | `id`, `outcome_id`, `position`, `name` | The hotels of an outcome, in plan order |
| `room` | `id`, `hotel_id`, `position`, `size` | The rooms of a hotel |
| `room_student` | `room_id`, `student_id` | The students in a room |

The store has no pair table. The view `pair_count` counts, for each outcome and each two students, the rooms that they
shared. It reads `room_student`, so the pairs cannot differ from the saved rooms.

The store makes `name_key` in Go with the function that the plan validation uses. `COLLATE NOCASE` of SQLite ignores the
case of the letters `A-Z` only, so `Zoë` and `ZOË` would be two students.

`PRAGMA user_version` holds the schema version. `store.Open` makes the file if necessary. For a new file it runs
`schema.sql`, which is one transaction and sets the version to 1. The connection string sets
`_pragma=foreign_keys(1)`, so each pooled connection enforces the foreign keys.

The store follows these rules:

- `month` and `name` identify a plan. The store holds one saved outcome per plan. A new save of the same plan replaces
  the earlier outcome in one transaction.
- `saved_as` in the plan file names the saved outcome of the plan. If the plan has a new name or month, the save renames
  that outcome in the same transaction. If another outcome already has the new name and month, the save stops.
- When `solve` reads the history for a plan, it leaves out the saved outcome of that same plan. If it did not, a
  second solve of the plan would avoid its own earlier rooms.
- The store matches a student across plans by name. A student whose name changes between trips counts as a new
  student.
- A reroll writes nothing.

The plan files and the store hold the names of students, who are usually minors. This is the PIPEDA and GDPR concern
in this design. Roomplan stores names only, keeps them in local files and makes no network call. `.gitignore` excludes
the plan files and `*.db`, and the tests use invented names.

## Commands

```text
roomplan setup                              Ask for the trip, students, hotels and store, then write a plan file
roomplan template students|hotels           Print a CSV template for Google Sheets
roomplan validate <plan.toml>               Check a plan file, with --format json for another program
roomplan solve <plan.toml>                  Solve a plan, then save the outcome, reroll or quit
roomplan history list                       List the saved outcomes
roomplan history show <id>                  Show the rooms of one saved outcome
roomplan history pairs [student]            Show how many times each pair roomed together
roomplan completion fish                    Print the fish completion script
roomplan version                            Print the version
```

### `roomplan solve`

| Flag | Effect |
|---|---|
| `--seed <id>` | Use this seed in place of the seed in the plan file |
| `--reroll` | Use a new random seed |
| `--save` | Save the outcome without a question |
| `--export` | Write the plan file with the seed of this outcome |
| `--format text\|json` | Set the output format. The default is `text`. |
| `--db <path>` | Set the path of the history store |
| `--no-history` | Do not read or write the history store |
| `--from <n>` | Keep the outcome of the hotels before hotel `n`, as `stayed = true` does |

`roomplan solve -` reads the plan from standard input.

`solve` asks questions only when standard input and standard output are a terminal and the format is `text`. With
`--save` or `--export` it does that action and asks nothing. Without questions it prints one outcome and exits,
so a script or the later app can call it.

```text
$ roomplan solve 2027-01-roomplan_k7m2xq.toml
Seed k7m2xq

First hotel
  Room 1 (2)    Avery Example, Jordan Example
  Room 2 (2)    Blake Example, Morgan Example
  ...
  Room 11 (1)   Casey Example

Repeated pairs: none

[s] Save outcome   [r] Reroll   [e] Export plan file   [q] Quit
```

| Key | Effect |
|---|---|
| `s` | Save the outcome to the history store. If the store does not exist, offer to make it. Then offer to export the plan file. |
| `r` | Make a new seed and show the new outcome. Save nothing. |
| `e` | Write the plan file with the current seed. Save nothing to the history store. |
| `q` | Exit. Save nothing. |

The export writes `<month>-roomplan_<seed>.toml` next to the plan file. The menu asks before it replaces a file.
`--export` cannot ask, so it stops with an error if the file exists.

With `--format json`, the output is one JSON object:

```json
{
  "schema": 1,
  "seed": "k7m2xq",
  "solver_version": 2,
  "saved": false,
  "hotels": [
    {
      "name": "First hotel",
      "rooms": [
        { "position": 1, "size": 2, "students": ["Avery Example", "Jordan Example"] }
      ],
      "repeats": [
        { "students": ["Avery Example", "Jordan Example"], "times_before": 1 }
      ]
    }
  ]
}
```

`saved` is true when the history store has exactly these rooms for this plan.

Exit code 0 means success. Exit code 1 means failure, with the messages on standard error.

### `roomplan setup`

`setup` needs a terminal. It asks for these items in order:

1. The trip name and the month. The default month is the current month.
2. The students: from a text file, from a CSV file, or typed one name per line. `setup` shows the count. It asks again
   for a file with a duplicate name, and it refuses a typed name that is a duplicate.
3. The hotels: typed, or from a CSV file. A typed hotel has a name and its rooms, for example `10x2 1x1` for 10 rooms
   of 2 and 1 room of 1. `setup` shows the beds and the students of each hotel, and it asks again if the beds are too
   few.

Then `setup` writes the plan file with a new seed. After that, it offers to make the history store if the store does not
exist, and it prints the `roomplan solve` command for the plan file. The plan file comes first, so that an error in the
store does not lose the answers.

### Import formats and templates

| Source | Format |
|---|---|
| Text file of students | One name per line. Empty lines and lines that start with `#` do not count. |
| CSV file of students | A header row with a `name` column. Other columns do not count. |
| CSV file of hotels | A header row with the columns `hotel`, `room_size` and `room_count`. One row per room size of a hotel. |

The CSV reader accepts what Google Sheets and Excel write: a byte order mark, CRLF line ends and quoted fields. It
ignores the case of the header names. A file that is not UTF-8 is an error, because its accents would be wrong in the
plan file.

`roomplan template students` prints:

```csv
name
Avery Example
Blake Example
```

`roomplan template hotels` prints:

```csv
hotel,room_size,room_count
First hotel,2,10
First hotel,1,1
Second hotel,2,6
Second hotel,3,3
Third hotel,3,7
```

In Google Sheets, **File > Import > Upload** loads a template. **File > Download > Comma-separated values (.csv)**
saves the sheet for `setup`.

### Fish completion

`roomplan completion fish > ~/.config/fish/completions/roomplan.fish` installs the completion. Cobra makes the script
and completes the commands and flags. The script from cobra v1.10.2 completes the commands in fish 4.10.0.

Roomplan adds these completions:

| Position | Completes |
|---|---|
| Plan file argument of `solve` and `validate` | `.toml` files, or all files if no `.toml` file matches |
| `--format` | `text`, `json` |
| `--db` | `.db` files, or all files if no `.db` file matches |
| Argument of `template` | `students`, `hotels` |
| Argument of `history show` | IDs of the saved outcomes |
| Argument of `history pairs` | Student names from the history store |

## Commits

Each commit builds and passes `mise run test` and `mise run lint_only`. Each commit also adds its commands to
`docs/usage.md`. `README.md` stays at a two-sentence outline and, from commit 6, a GIF.

The solver comes early because it has the most risk. `setup` comes after the store because it offers to make the
store. Commits 3 and 5 add a package with its tests and no command, so a reviewer can read the method and the schema
without other changes around them.

### 1. CLI skeleton with fish completion

- `go.mod`, `cmd/roomplan/main.go`, and `internal/cli` with the root command and `version`.
- The `completion` command that cobra supplies.
- `mise.toml` with the Go version and the tasks `build`, `test` and `lint_only`. `lint_only` runs `gofmt -l` and
  `go vet`.
- `.gitignore` for the binary, `*.db` and `*-roomplan_*.toml`.
- `docs/usage.md` with the build steps and the fish completion install.
- Tests: `roomplan completion fish` prints a script.
- Check by hand: `roomplan completion fish | source`, then `roomplan <Tab>`.

### 2. Plan file

- `internal/plan`: the plan type, `Load`, `Save`, `Validate`, seed IDs and the file name.
- `roomplan validate <plan.toml>`, with `.toml` completion.
- `testdata/example.toml`: the example from the brief with invented names.
- Adds `github.com/BurntSushi/toml`.
- Tests: a write and read of a plan gives the same plan. One test per validation rule. An unknown key is an error. A
  syntax error shows its line. A new seed uses the correct characters.
- Check by hand: change `testdata/example.toml` to have too few beds, then run `roomplan validate`.

### 3. Solver

- `internal/solver`: `Solve`, the cost, the search, the generator per hotel and `Version`.
- The mise task `check_wasm`.
- Tests:
  - The example has no repeated pair in 3 hotels.
  - 4 students in 2 rooms of 2 for 4 hotels: hotel 4 repeats exactly 2 pairs.
  - The same seed gives the same outcome. Two different seeds give different outcomes.
  - A different order of the student names gives the same outcome.
  - A change to hotel 3 keeps the outcomes of hotels 1 and 2.
  - A hotel with more beds than students puts each student in one room.
  - A pair in the history does not room together when a free choice exists.
  - 7 hotels with 7 rooms of 3 have no repeated pair for 20 seeds. This case needs more than one try.
  - The test file holds the outcomes of a small plan for one seed.

### 4. `roomplan solve` with preview, reroll and export

- `internal/cli/solve.go` and `internal/prompt`.
- Text output and JSON output.
- The flags `--seed`, `--reroll`, `--export` and `--format`, and `-` for standard input.
- The keys `r`, `e` and `q`. The key `s` comes in commit 6.
- Tests: golden files for the text of the example, and for the text and the JSON of a small plan with repeats. A
  session with `r`, `r`, `q` shows three seeds and writes no file. Input that is not a terminal gives one outcome and
  no question.
- Check by hand: `roomplan solve testdata/example.toml`, then reroll, then export.

After this commit, a user with a hand-written plan file can use the tool from start to end, without history.

### 5. History store

- `internal/store`: `Open`, `SaveOutcome`, `PairCounts` and `Outcomes`.
- The schema and the `pair_count` view.
- Adds `modernc.org/sqlite`. The `go.sum` changes of the driver stay in this commit.
- Tests, each on a database in `t.TempDir()`:
  - `Open` makes a new file, and a second `Open` keeps its data.
  - A saved outcome reads back with the same rooms.
  - Two outcomes with a shared pair give a count of 2 for that pair.
  - A new save of the same plan replaces the earlier outcome and its rooms.
  - `PairCounts` leaves out the plan that the caller names.
  - `Zoë` and `ZOË` are one student.
  - A save that fails keeps the earlier outcome.

### 6. Save outcome and solve with history

- `solve` reads the pair counts from the store and gives them to the solver.
- The key `s`, the offer to make the store, and the offer to export after a save.
- The flags `--save`, `--db` and `--no-history`, and the `ROOMPLAN_DB` variable.
- The text output names each repeated pair and how many times the pair roomed together before.
- A GIF in `README.md` that shows `roomplan solve` on the example.
- Tests:
  - The test saves plan A. Plan B has the same students, and its outcome has no pair from plan A.
  - A session with `r`, `r`, `q` leaves the store file unchanged.
  - A second save of a plan leaves one outcome for that plan.
  - `--no-history` makes no store file.
- Check by hand: solve and save the example, copy it to a new `name`, and solve the copy.

### 7. Roster import and CSV templates

- `internal/roster`: the readers for the three import formats.
- `roomplan template students|hotels`, with `-o <file>`.
- Tests:
  - The readers accept a byte order mark, CRLF line ends, quoted commas, a header in capitals and extra columns.
  - A missing `name` column, a file that is not UTF-8, and a `room_size` that is not a number are errors.
  - The output of each template reads back through its reader.

### 8. `roomplan setup`

- `internal/cli/setup.go`: the walk-through from the Commands section.
- Tests, each a scripted session on `internal/prompt`:
  - Typed students and typed hotels give the expected plan file.
  - Students and hotels from CSV files give the expected plan file.
  - A duplicate name makes `setup` ask again.
  - A hotel with too few beds makes `setup` ask again.
  - The answer `n` to the store offer makes no store file.
- Check by hand: run `roomplan setup` with the two templates, then `roomplan solve` on the new file.

### 9. `roomplan history`

- `history list`, `history show <id>` and `history pairs [student]`, each with `--format` and `--db`.
- Completion of outcome IDs and student names from the store.
- Tests: golden files for the text and the JSON of each command. The completion function returns the names in the
  store.

### 10. `solve --from`

The brief does not ask for this flag. It covers a change in the middle of a trip, for example a student who leaves
after hotel 1. Without the flag, the solve also changes hotel 1, which is in the past, and a save replaces its real
rooms.

The user removes the name from the plan file and runs `roomplan solve <file> --from 2`. Roomplan keeps the saved rooms
of hotel 1 and counts them as history. It solves hotel 2 and the later hotels with the new list of students.

- `--from <n>` on `solve`. A save with `--from` replaces hotel `n` and the later hotels only.
- Tests: a save with `--from 2` keeps the rooms of hotel 1. The student who left is in no room of hotel 2 or hotel 3.
  `--from` without a saved outcome is an error.

## The web app

`web/` holds a SvelteKit app for the same work in a browser. [`planning/web-ui.md`](../planning/web-ui.md) has its design,
and [`docs/usage.md`](usage.md#web-app) says how to start it.

The app runs on the computer of the teacher. The program `roomplan_web` holds the pages and a Go server, which is in
`internal/server`. The server runs the commands of `internal/cli` in its own process. It uses `validate -` to read a plan
file, and `solve -` with `--reroll` or `--save` for the rooms. These commands are the only solver, and the only code that
opens the history store. [`planning/release-ease-of-use.md`](../planning/release-ease-of-use.md) has this design.

The app calls a server and does not load a wasm build, because the history store needs the SQLite file on disk.
`modernc.org/sqlite` does not build for `js/wasm`. A wasm preview without history stays possible, because
`internal/solver` and `internal/plan` build for `js/wasm`.
