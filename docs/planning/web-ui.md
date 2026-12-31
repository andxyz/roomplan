# Roomplan web app: incremental plan

This plan divides the web app into 20 tasks, T1 to T20. Each task is one commit that an agent can complete and a
person can review.

The Node.js server of this plan no longer exists. A Go server has its place since task DX5 of
[`release-ease-of-use.md`](release-ease-of-use.md).

## Checklist

- [x] T0. This plan

The CLI: the plan file holds all of a trip

- [x] T1. `draft = true` marks an unfinished plan file
- [x] T2. `roomplan validate` reads standard input and prints JSON
- [x] T3. The plan file holds the rooms
- [x] T4. `solve` keeps the rooms of the file, and `stayed = true` makes them final
- [x] T5. A save follows the trip when its name changes

The app: the base

- [x] T6. A SvelteKit app in `web/`, with the look and the mise tasks
- [x] T7. The server calls `roomplan`
- [x] T8. The trip in the page, the step bar and the Trip step

The steps of the input

- [x] T9. The Students step
- [x] T10. The Hotels step
- [x] T11. Students and hotels from a file
- [x] T12. The problems of a plan, each with a Fix button
- [x] T13. Download and open a plan file

The rooms

- [x] T14. The Rooms step: names on beds
- [x] T15. The roommates of a student
- [x] T16. Reshuffle and Save
- [x] T17. Stays that are over
- [x] T18. A new trip, also with the same students

The end

- [x] T19. `mise run web` starts the app
- [x] T20. The docs, the full check and the result

## Context

A teacher takes a class on a trip with several hotels, often a few weeks apart. At each hotel, the students share a room
with different classmates. The `roomplan` CLI solves this. But `roomplan setup` is slow for the input, and a text list
is a poor view of the result.

The web app makes both easy, first on a phone and also on a desktop. It is a SvelteKit app with Tailwind CSS in `web/`.
Its server starts the `roomplan` binary for each request. The binary stays the only solver and the only program that
touches the SQLite history store.

The app stores no trip. The teacher downloads a plan file, and opens it later to continue. So the plan file must hold
all of a trip, also an unfinished one, and the CLI changes first (T1 to T5).

Read these before a task:

- The design: the [Roomplan UI canvas](https://claude.ai/artifact/TSdVGgXhJnL8QvM4F1GusK), a private prototype that
  works. [Play it from the first screen](https://claude.ai/artifact/TSdVGgXhJnL8QvM4F1GusK#play-Main). Its source is the
  file `project/Main.dc.html` of the artifact, and the developer also has it as `roomplan-design.dc.html`. It holds the
  markup, the copy, the colors and the logic of the screens.
- `docs/usage.md`: the commands, the plan file and the CSV formats.
- `docs/implementation-plan.md`: the design of the CLI.
- `internal/plan/validate.go` and `internal/roster/roster.go`: the rules that the forms must match.

## Design

### Where the data is

| Data | Place | It stays until |
|---|---|---|
| The trip in work: name, month, students, hotels, seed and rooms | The memory of the page | The page reloads |
| A copy of the trip in work | `sessionStorage` of the tab | The tab closes |
| The save of a trip | A plan file that the teacher downloads and opens | The teacher deletes the file |
| The rooms of saved trips, for the pairs that a later trip avoids | The history store, through `roomplan solve --save` | Someone deletes `roomplan.db` |

- The server keeps no trip and no draft. Each request brings the full plan, and the answer goes back to the page.
- The plan file is the save. The teacher downloads it on request, also for a draft.
- A phone can reload a tab in the background, for example while the teacher copies names from another app. The copy in
  `sessionStorage` brings the trip back after a reload. No other tab, device or server sees it.
- The plan file, the copy in the tab and the history store hold names of students, who are usually minors. This is the
  PIPEDA and GDPR concern of this design. The names stay on the devices of the teacher.

### The plan file

The plan file gets four optional keys. `schema` stays 1, and an older `roomplan` reports the new keys as unknown keys.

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

[saved_as]
month = "2027-01"
name = "Winter trip"

[[hotels]]
name = "First hotel"
stayed = true
outcome = [
  ["Avery", "Blake"],
  ["Casey"],
]

[[hotels.rooms]]
size = 2
count = 1

[[hotels.rooms]]
size = 1
count = 1
```

| Key | Place | Meaning |
|---|---|---|
| `draft` | Top level, after `schema` | `true` when the plan is not finished |
| `saved_as` | Top level | The `month` and `name` under which the history store has the rooms of this trip |
| `stayed` | A hotel | `true` when the stay is over. The rooms of this hotel do not change. |
| `outcome` | A hotel | The rooms of the hotel in room order. Each room is a list of names, and an empty room is `[]`. |

- The room order comes from `rooms`. In the example, room 1 is the room of 2 and room 2 is the room of 1.
- In a draft, the CLI checks the syntax, the keys and the types. It does not check that the plan is complete, so a plan
  with no hotels or with too few beds is a correct file.
- An outcome fits the plan when it has one list for each room, no list is longer than its room, each student of the
  plan is in exactly one list, and no other name is in a list. Names compare as in `plan.NameKey`.
- The stayed hotels are the first hotels of the plan. A stayed hotel needs an outcome with one list for each room and no
  list longer than its room.
- A stayed hotel can hold a name that is not in `students`, because a student can leave after the stay. The rule "a bed
  for each student" does not apply to it, so a student who joins late does not make a finished hotel invalid.
- An outcome of a hotel that is not stayed is never an error. If it does not fit, `solve` makes new rooms.

### Which rooms `solve` keeps

1. A stayed hotel keeps its rooms.
2. After the stayed hotels, a hotel keeps its rooms while its outcome fits the plan.
3. From the first hotel whose outcome is missing or does not fit, `solve` makes new rooms for that hotel and for each
   later hotel. A later hotel avoids the pairs of the hotels before it, so it cannot keep rooms that an earlier change
   made out of date.
4. With `--seed` or `--reroll`, only the stayed hotels keep their rooms.
5. `--from n` treats the hotels before `n` as stayed. Their rooms come from the plan file. If the file has no rooms for
   them, they come from the history store, as before.

So a plan file that the teacher opens shows exactly its rooms, also when another trip changed the history store in
between. A change to the students or to a hotel gives new rooms only where the stay is not over.

`solver.Version` stays 2. These rules change which hotels the CLI solves, and not the rooms that the solver gives.

### The history store and the name of a trip

- `--save` writes the rooms of all hotels to the history store under `month` and `name`, as today. It then sets
  `saved_as` in the plan.
- The teacher can change the name or the month after a save. `saved_as` then still names the old entry. `solve` leaves
  that entry out of the pair history, and the next `--save` renames it before it replaces its rooms.
- If another entry already has the new month and name, `--save` stops with an error.
- In the JSON output, `saved` is true when the history store has exactly these rooms for this trip. The app shows "Save
  these rooms" while `saved` is false.

### The app

| Route | Holds |
|---|---|
| `/` | The Trip step |
| `/students` | The Students step |
| `/hotels` | The Hotels step |
| `/rooms` | The Rooms step, or the list of problems |
| `POST /api/read` | The text of a plan file goes to `roomplan validate - --format json` |
| `POST /api/rooms` | A plan and an action go to `roomplan solve - --format json --db <path>` |

The actions of `/api/rooms` are `show`, `reshuffle` (adds `--reroll`) and `save` (adds `--save`).

| Module | Holds |
|---|---|
| `web/src/lib/plan.ts` | The `Plan` type with the keys of the plan file, `toTOML`, `fileName`, `nameKey`, `newSeed` |
| `web/src/lib/trip.svelte.ts` | The trip in work as runes state, its changes, the undo notes and the copy in `sessionStorage` |
| `web/src/lib/problems.ts` | `findProblems`: each problem of a plan with its step and its text |
| `web/src/lib/roster.ts` | The readers for CSV and text files of students and hotels |
| `web/src/lib/rooms.ts` | The text of the Rooms step: the verdict, the repeated pairs and the roommates of a student |
| `web/src/lib/server/roomplan.ts` | The only code that starts the binary: `read`, `solve` and `version` |
| `web/src/lib/components/` | The components of the four steps |

- The pages render in the browser only (`ssr = false`), because only the browser has the trip.
- The page calls the server with `fetch` and JSON. It uses no form actions: without `ORIGIN`, adapter-node takes `https`
  as the protocol, so the origin check of SvelteKit can refuse a form post over plain HTTP.
- The server sends the plan to the binary as TOML on standard input, with `child_process.execFile`. It reads JSON from
  standard output. Problems are text on standard error with exit code 1.
- `toTOML` writes the same text as `plan.Save` in `internal/plan/plan.go`. The download and the request to the binary use
  the same text.
- The app reads a plan file through the binary, so it needs no TOML reader of its own.
- TypeScript checks the plan while the teacher types, and it reads the CSV files. The binary stays the judge: tests
  compare `findProblems` and the readers with the binary.
- The prototype has a small solver in JavaScript (`arrange` and `solve`) so that it runs alone. The app does not get
  it.

The buttons, where the app differs from the prototype:

- Each step keeps its "next" button. On the Rooms step, the main button is "Save these rooms", and it writes the history
  store. Reshuffle stays beside it.
- The header gets "Download plan file" on each step. The browser makes the file from `toTOML`, with the name that the
  CLI uses: `<month>-roomplan_<seed>.toml`. The file has `draft = true` while `findProblems` finds a problem.
- The header also gets a menu with "Open plan file", "New trip" and "New trip with these students".
- The seed has no field. It comes with the plan file, and Reshuffle makes a new one.
- There is no swap of students by hand.

The server reads these environment variables:

| Variable | Meaning |
|---|---|
| `ROOMPLAN_BIN` | The path of the `roomplan` binary |
| `ROOMPLAN_DB` | The path of the history store. The server gives it to each call as `--db`. |
| `HOST`, `PORT` | The address of the built app. The mise tasks set `HOST=0.0.0.0`. |

The app listens on all network addresses, so a phone on the same network can open it. Each device on that network can
then call the two server routes, and the app has no login. Access control is not in this pass.

### Look

Headings are in Bricolage Grotesque, and body text is in Figtree. Most sizes are on the default scale of Tailwind, and
a tap target is at least 44 px. A warning color always comes with words.

```css
@theme {
  --font-display: "Bricolage Grotesque", "Trebuchet MS", sans-serif;
  --font-sans: "Figtree", "Segoe UI", sans-serif;
  --color-ground: #edf1ee;  /* page */
  --color-ink: #1c2b2a;     /* text */
  --color-muted: #4a5f59;   /* secondary text */
  --color-primary: #0f5c4d; /* buttons, current step, selected name */
  --color-line: #6f857e;    /* input borders */
  --color-room: #dce7e1;    /* rooms and beds */
  --color-warn: #a63f08;    /* problems and repeated pairs, always with words */
}
```

The prototype loads the fonts from Google Fonts. The app serves them from its own packages
(`@fontsource-variable/bricolage-grotesque` and `@fontsource-variable/figtree`). It then works without the internet, and
the browser sends no request to Google.

### Tools and mise tasks

| Tool | Version | Reason |
|---|---|---|
| Node.js | 26.7.0 | The active LTS line |
| pnpm | 12.29.0 | It does not run the build scripts of a dependency unless `allowBuilds` names it |
| SvelteKit | 3 | With Svelte 5, Vite 8 and `@sveltejs/adapter-node` |
| Tailwind CSS | 4 | The `@theme` block above is its config |
| Vitest | 5 | Unit tests, and the tests that call the binary |
| Playwright | 1.66 | Browser tests on a phone size and a desktop size |

Each web task in `mise.toml` names Node.js and pnpm in its own `tools`, as `verify_solver` does for `uv`. A build of
`roomplan` then still needs Go only.

| Task | Does | From |
|---|---|---|
| `web_setup` | Installs the packages of `web/pnpm-lock.yaml` | T6 |
| `web_dev` | Starts the Vite dev server on `0.0.0.0` | T6 |
| `web_build` | Builds the app to `web/build` | T6 |
| `web_lint_only` | Runs Prettier, ESLint and `svelte-check` | T6 |
| `web_test` | Runs Vitest. It depends on `build`, because the tests call `bin/roomplan`. | T6 |
| `web_setup_browser` | Downloads the Chromium of Playwright | T8 |
| `web_test_browser` | Runs Playwright on the built app | T8 |
| `web` | Builds the binary and the app, then starts the app | T19 |
| `test_everything` | Runs all checks of the Go code and of the app | T6 |

### Tests

- Vitest covers the modules in `web/src/lib`. The tests of `server/roomplan.ts` call the real binary, each with a history
  store in a temporary folder.
- Playwright covers the main flow, on a screen of 390 by 844 and on a screen of 1280 by 860. It runs on the built app
  (`node build`), because SvelteKit makes its origin checks only in production.
- The Go tests keep their style: the `testing` package only, golden files in `testdata`, and a store in `t.TempDir()`.

## Tasks

Each task is one commit on top of the task before it. The branch builds and passes its checks after each task, so a
review can stop at any of them.

- A task ships something that a person can see or run.
- A task has about 100 to 400 lines written by hand. Generated files come on top.
- A task that adds a command, a key, a mise task or an environment variable adds it to `docs/usage.md` in the same
  commit.
- The commit message gives the reason for the change. The commit also ticks the box of its task in this file.
- A screen task compares the app with its artboard at 390 px and at 1280 px.

### T1. `draft = true` marks an unfinished plan file

After this commit, the CLI accepts a plan file that is not finished.

- `internal/plan/plan.go`: `Plan.Draft` with the key `draft`. `plan.Save` writes it after `schema` and leaves it out
  when it is false.
- New `plan.Decode`: the syntax, the unknown keys and the types. `plan.Read` is `Decode`, and then `Validate` for a plan
  that is not a draft.
- `roomplan validate` says that the file is a draft, and it lists what is missing with the messages of `Validate`. Its
  exit code is 0.
- `roomplan solve` refuses a draft and lists what is missing. If nothing is missing, it says to remove `draft = true`.
- `docs/usage.md`, and the list of rules in `docs/implementation-plan.md`.

Proof: a draft with no hotels reads. A draft with an unknown key or a wrong type fails. `validate` names the missing
hotels and exits with 0. `solve` fails on a draft.

Look at: the two messages for a draft.

### T2. `roomplan validate` reads standard input and prints JSON

After this commit, a program can read each plan file through the CLI. T13 opens a plan file this way.

- `validate -` reads standard input, as `solve -` does.
- `--format json` through `addFormatFlag` in `internal/cli/output.go`. The output is
  `{"plan": {...}, "problems": [...]}`. The keys of `plan` are the keys of the plan file, so the plan types get JSON
  tags.
- The exit code is 0 for a complete plan and for a draft. It is 1 for a plan with problems that is not a draft, and the
  JSON is still on standard output.
- A file that `Decode` cannot read gives exit code 1, the message on standard error, and no JSON.

Proof: golden files in `internal/cli/testdata` for the example, for a draft and for a plan with two problems. A syntax
error prints no JSON.

Look at: the JSON of the draft.

### T3. The plan file holds the rooms

After this commit, an exported plan file shows who is in each room.

- `plan.Hotel.Outcome` with the key `outcome`. It has its own `MarshalTOML` for one room per line, as `Students` has for
  one student per line.
- `solve` puts the rooms of each hotel into the plan after it solves. `--export`, the key `e` and
  `validate --format json` then carry them.
- `plan.Read` accepts the key. `solve` does not read it yet, so each command gives the same rooms as before this commit.
- New `testdata/example-rooms.toml`: the example with its rooms, as `solve --no-history --export` writes it. T7 compares
  `toTOML` with it.

Proof: an export and a load give the same rooms. The golden file matches. The JSON of T2 has the `outcome` lists.

Look at: the layout of `outcome` in `testdata/example-rooms.toml`.

### T4. `solve` keeps the rooms of the file, and `stayed = true` makes them final

After this commit, the plan file alone brings a solution back, and a finished stay never changes.

- `plan.Hotel.Stayed` with the key `stayed`, and a function in `internal/plan` for "an outcome fits the plan".
- `internal/plan/validate.go`: the rules for a stayed hotel from "The plan file".
- `internal/cli/solve.go`: the five rules of "Which rooms `solve` keeps". The kept hotels go to `solver.Solve` as its
  `kept` argument, which exists today for `--from`.
- `docs/usage.md`: the section "Change the plan in the middle of a trip" now starts from `stayed = true`.

Proof:

- A file with rooms gives the same rooms again, also after a save of another trip changed the history store.
- With hotel 1 stayed and one student removed, hotel 1 keeps its rooms with that student. Hotels 2 and 3 get new rooms
  without the student.
- An outcome that does not fit gives new rooms for its hotel and for each later hotel.
- `--reroll` changes only the hotels that are not stayed.
- A stayed hotel after a hotel that is not stayed is an error, and so is a stayed hotel with no outcome.
- A plan with more students than beds in a stayed hotel is valid.
- `TestSolveFrom` still passes, and `--from 2` on a file with rooms keeps hotel 1 from the file.

Look at: the keep rules in `solve.go`, next to this plan.

### T5. A save follows the trip when its name changes

After this commit, a trip that gets a new name or month keeps one entry in the history store.

- `plan.Plan.SavedAs` with the key `saved_as`, a table with `month` and `name`.
- `internal/store/store.go`: `SaveOutcome` renames the entry that `saved_as` names, in the transaction of the save. It
  stops if another entry has the new month and name.
- `internal/cli/solve.go`: the pair history leaves out the entry that `saved_as` names. `--save` and the key `s` set
  `saved_as` in the plan.
- The `saved` field of the JSON output is true when the history store has exactly these rooms for this trip. The
  comparison ignores the order of the names in a room.
- New `testdata/example-stayed.toml`: the example with `saved_as` and a stayed first hotel, as the CLI writes it.

Proof: a save, a new name and a second save leave one entry, with the ID of the first. A second solve of a renamed trip
does not avoid its own rooms. A name that another entry has is an error, and both entries keep their rooms. `saved` is
true for a solve after a save, and false after `--reroll`.

Look at: the transaction in `SaveOutcome`.

### T6. A SvelteKit app in `web/`, with the look and the mise tasks

After this commit, `mise run web_dev` shows the Roomplan wordmark with the fonts and the colors of the design.

- `pnpm dlx sv create --template minimal --types ts --no-add-ons --install pnpm web`. Then `sv add` for `tailwindcss`,
  `sveltekit-adapter="adapter:node"`, `eslint`, `prettier`, `vitest="usages:unit"` and `playwright`.
- SvelteKit 3 has no `svelte.config.js`. The adapter is an option of `sveltekit()` in `web/vite.config.ts`.
- `web/src/app.css` has the `@theme` block of "Look", and it imports the two font packages.
- The root layout sets `ssr = false`, and it shows the page color and the wordmark.
- `mise.toml`: the tasks that "Tools and mise tasks" lists from T6.
- `.gitignore` gets the build folders of `web/`. `docs/usage.md` gets a section "Web app" with `mise run web_dev`.

Proof: the page looks the same at 390 px and at 1280 px as the top of the artboards. The network panel shows no request
to another host. `mise run build` still installs Go only. `mise run test_everything` passes.

Look at: `mise.toml`, and `allowBuilds` in `web/pnpm-workspace.yaml`.

### T7. The server calls `roomplan`

After this commit, the app can read and solve a plan through the binary, and it says when the binary is missing.

- `web/src/lib/plan.ts`: the `Plan` type, `toTOML`, `fileName` and `nameKey`.
- `web/src/lib/server/roomplan.ts`: `read`, `solve` and `version`. Each one starts the binary with `execFile` and writes
  the TOML to its standard input. A failure is a `RoomplanError` with the lines of standard error.
- The server stops at its start with a clear message when `ROOMPLAN_BIN` or `ROOMPLAN_DB` is not set.
- The foot of the page shows the output of `roomplan version`, or "The `roomplan` program is missing. Run
  `mise run build`."

Proof, with Vitest and the real binary:

- `toTOML` gives the text of `testdata/example.toml`, `example-rooms.toml` and `example-stayed.toml`, byte for byte.
- A name with quotes, a backslash and an accent comes back unchanged from `read`.
- `solve` of the example gives the rooms of `roomplan solve testdata/example.toml` with an empty history store.
- A plan with too few beds gives a `RoomplanError` with the message of the CLI.
- A missing history store gives rooms and a note. `save` makes the store.

Look at: `roomplan.ts`, the only file that starts a process.

### T8. The trip in the page, the step bar and the Trip step

After this commit, a teacher can name a trip, move between the four steps, and reload the page without a loss.

- `web/src/lib/trip.svelte.ts`: the trip in work. A new trip has no name, the current month and a new seed from the
  alphabet of `plan.NewSeed`. Each change goes to `sessionStorage`, and the start of the page reads it back.
- The layout with the step bar: Trip with the month, Students and Hotels with their counts, and Rooms. The steps have
  their own routes, so the back button works.
- The Trip step: the name, the month and the year, and "Next: Students". The other three routes show their heading only.
- Playwright with two projects, 390 by 844 and 1280 by 860. Its `webServer` builds the app and starts `node build` with
  a history store in a temporary folder. New tasks `web_setup_browser` and `web_test_browser`.

Proof: a browser test types a name, reloads, and finds the name. A second test goes through the four steps with the step
bar and with the back button.

Look at: the [Trip artboard](https://claude.ai/artifact/TSdVGgXhJnL8QvM4F1GusK#artboard-Main).

### T9. The Students step

After this commit, a teacher can enter a class by hand or paste it from a sheet.

- One input adds a name with Enter or with "Add". A paste of two or more lines adds each line, and it skips a first line
  `name`.
- The list has a number and an input for each name, so a name is editable in place. Each name has a remove button.
- A name that occurs more than once gets the word "repeat". The comparison uses `nameKey`, so it ignores case and extra
  spaces. The app never drops a repeated name, because it can be two real students.
- "Remove all" and a paste show a note with Undo.
- The first visit shows the input and the help text only.

Proof: unit tests for the paste, the repeats and Undo. A browser test pastes the 21 names of `testdata/example.toml`,
adds `kai`, and finds "repeat" on both.

Look at: the artboards [Students](https://claude.ai/artifact/TSdVGgXhJnL8QvM4F1GusK#artboard-Students),
[first visit](https://claude.ai/artifact/TSdVGgXhJnL8QvM4F1GusK#artboard-Empty) and
[desktop](https://claude.ai/artifact/TSdVGgXhJnL8QvM4F1GusK#artboard-DesktopStudents).

### T10. The Hotels step

After this commit, a teacher can enter the hotels in the order of the stays, and each hotel shows if it has enough beds.

- A card for each hotel: its number, its name, and buttons to move it earlier, to move it later and to remove it. A
  removal shows a note with Undo.
- A row for each room size, with one stepper for the number of rooms and one for the beds. The values are 1 to 99.
- The card draws each room with its beds. A bed that is missing is a dashed outline.
- The status line counts as the teacher types, for example "19 beds for 22 students, 3 more needed".
- "Add a room size", "Add a hotel" and "Put students in rooms".

Proof: unit tests for the bed count and the status line. A browser test enters the three hotels of the example and
reads "21 beds for 21 students, none spare" on each.

Look at: the artboards [Hotels](https://claude.ai/artifact/TSdVGgXhJnL8QvM4F1GusK#artboard-Hotels),
[not enough beds](https://claude.ai/artifact/TSdVGgXhJnL8QvM4F1GusK#artboard-Problems) and
[desktop](https://claude.ai/artifact/TSdVGgXhJnL8QvM4F1GusK#artboard-DesktopHotels).

### T11. Students and hotels from a file

After this commit, a teacher can import the class and the hotels from Google Sheets or Excel.

- `web/src/lib/roster.ts`: the rules of `internal/roster/roster.go`. It accepts a byte order mark, CRLF line ends, quoted
  fields, a header in capitals, other columns and empty rows. In a text file it skips lines that start with `#`.
- A file that is not UTF-8, a missing column and a room size that is not a whole number are errors with a clear text.
- "Import a file" on the Students step and on the Hotels step. The note says how many names or hotels came from which
  file, and it has Undo.
- "What the file should look like" on both steps.

Proof: Vitest runs the cases of `internal/roster/roster_test.go` on the TypeScript readers. A test reads the output of
`roomplan template students` and `roomplan template hotels`, so the templates and the readers cannot differ.

Look at: `roster.ts` next to `roster.go`.

### T12. The problems of a plan, each with a Fix button

After this commit, the app says what stops the rooms, and one tap goes to the step that corrects it.

- `web/src/lib/problems.ts`: `findProblems` gives each problem with its step and its text. The texts are those of the
  prototype.
- The step bar shows "Ready" or, for example, "2 to fix" on Rooms. The Students step and the Hotels step list their own
  problems.
- The Rooms step lists all problems while there are any, each with a Fix button to its step.

Proof: Vitest has one case for each rule. A second test takes a table of plans and checks that `findProblems` finds
nothing exactly when `roomplan validate` accepts the plan. A browser test follows a Fix button.

Look at: the [something to fix artboard](https://claude.ai/artifact/TSdVGgXhJnL8QvM4F1GusK#artboard-Blocked), and the
texts in `problems.ts`.

### T13. Download and open a plan file

After this commit, a teacher can take a trip away as a file and continue with it later, also a draft.

- "Download plan file" in the header, on each step. The browser makes the file from `toTOML`, so the download needs no
  server.
- The file has `draft = true` while `findProblems` finds a problem. The button shows when the trip has changes that are
  not in a download yet.
- "Open plan file" in the header menu. The page sends the text to `POST /api/read`, and the plan of the answer replaces
  the trip in work. The page asks first when the trip has changes that are not downloaded.
- A plan with problems opens as a draft and shows its problems. A file that the CLI cannot read shows the messages of
  the CLI.

Proof: a browser test enters a trip with students and no hotels, downloads it, opens it in a new page, and finds the
same trip. `roomplan validate` accepts the downloaded file as a draft. A file with a syntax error shows the line of the
error.

Look at: the header on a 390 px screen.

### T14. The Rooms step: names on beds

After this commit, the app shows the rooms that the binary gives.

- `POST /api/rooms` with the action `show`.
- The page asks for the rooms when the Rooms step opens with a plan that has no problems. It puts the rooms of the
  answer into the trip as `outcome`, so the next download holds them.
- Each hotel shows its name, its count of rooms and empty beds, and its rooms with a name on each bed.
- The line under the title says "Everyone gets new roommates at every hotel." or how many pairs share a room again. Each
  hotel lists its repeated pairs in words.
- "Plan file for the command line" at the foot of the step: the file name, the text and "Copy plan file".
- A failure of the binary shows its messages on the step.

Proof: a browser test opens `testdata/example.toml` with an empty history store and reads the rooms of
`internal/cli/testdata/solve.txt`. A second test enters 4 students and 4 hotels with 2 rooms of 2, and reads 2 repeated
pairs at hotel 4.

Look at: the artboards [Rooms](https://claude.ai/artifact/TSdVGgXhJnL8QvM4F1GusK#artboard-Rooms) and
[repeated pairs](https://claude.ai/artifact/TSdVGgXhJnL8QvM4F1GusK#artboard-Repeats).

### T15. The roommates of a student

After this commit, a tap on a name shows who that student rooms with at each hotel.

- A name is a button. The tap marks the student and the roommates in each hotel.
- A panel stays at the foot of the screen. It has one line for each hotel: the roommates, "Room to themselves" or "Not
  at this hotel".
- A second tap on the name, or the close button, removes the panel.

Proof: a unit test for the roommates of a student in `web/src/lib/rooms.ts`. A browser test taps Kai and reads the three
lines of the panel.

Look at: the [desktop rooms artboard](https://claude.ai/artifact/TSdVGgXhJnL8QvM4F1GusK#artboard-DesktopRooms), which
has Kai selected.

### T16. Reshuffle and Save

After this commit, a teacher can ask for other rooms and can save the rooms that are good.

- "Reshuffle" sends the action `reshuffle`. The page keeps the seed and the rooms of the answer.
- "Save these rooms" sends the action `save`. The first save makes the history store, and the app does not ask about
  it. The page then sets `saved_as` in the trip.
- The button shows while the `saved` field of the answer is false. After a save, the page says that later trips avoid
  these roommates, and it says to download the plan file to keep the trip.
- A new name after a save needs no extra step: the next save sends `saved_as`, and the CLI renames the entry (T5).

Proof: a browser test enters the example from scratch, reshuffles, saves, reloads, and finds the same rooms with no
Save button. It then downloads the file, opens it in a new page, and finds the same rooms. A second test saves, changes
the name, saves again, and finds one entry in `roomplan history list`.

Look at: the Rooms step after a save.

### T17. Stays that are over

After this commit, a finished stay keeps its rooms when the plan changes.

- Each hotel on the Rooms step gets the checkbox "We've stayed here, keep these rooms". It shows when the rooms are
  saved or when a stay is already checked.
- A check sets `stayed = true` for that hotel and for each hotel before it. The removal of a check clears it for that
  hotel and for each hotel after it.
- The Hotels step shows a stayed hotel as fixed: no change, no move and no removal. A new hotel goes after the stayed
  hotels. `findProblems` has no bed rule for a stayed hotel.
- Reshuffle becomes "Reshuffle later hotels", and it goes away when each stay is over.

Proof: a browser test saves the example, checks hotel 1 and removes a student. Hotel 1 has the same rooms with that
student, and hotels 2 and 3 have new rooms without the student. The downloaded file brings this state back.

Look at: the [desktop rooms artboard](https://claude.ai/artifact/TSdVGgXhJnL8QvM4F1GusK#artboard-DesktopRooms), after
the first stay.

### T18. A new trip, also with the same students

After this commit, a teacher can start the next trip of the same class, and it avoids the saved pairs.

- "New trip" in the header menu starts an empty trip with a new seed.
- "New trip with these students" keeps the students only. The new trip has no name, no hotels, no rooms and no
  `saved_as`.
- Both ask first when the trip has changes that are not downloaded.

Proof: a browser test saves the example, starts a new trip with the same students, enters the same three hotels, and
finds no pair of the first trip in the new rooms.

Look at: the header menu.

### T19. `mise run web` starts the app

After this commit, one command builds all parts and starts the app for real use.

- `mise run web` depends on `build` and `web_build`. It starts `node build` with `HOST=0.0.0.0`, `ROOMPLAN_BIN` and
  `ROOMPLAN_DB`. The history store is `roomplan.db` in the folder of the repository.
- The start prints the address for this computer and the addresses for the local network.
- `docs/usage.md`: how to start the app, how to open it on a phone, the environment variables, and where the names of
  the students are.

Proof: a fresh clone runs `mise run web`, and a phone on the same network opens the printed address.

Look at: the "Web app" section of `docs/usage.md`.

### T20. The docs, the full check and the result

After this commit, the work is ready for a review.

- `README.md` gets one sentence about the app and a picture of the Rooms step on a phone.
- The last section of `docs/implementation-plan.md` says what the app is, and it points to `docs/usage.md`.
- Run `mise run test_everything`, and do the checks by hand of "Checks".
- This file gets a "Result" section: how to run the app, what changed from this plan, and what in the design did not
  work in real use.

Proof: `mise run test_everything` passes, and each line of "Done when" has a test or a check by hand.

Look at: the "Result" section.

## Done when

- On a phone-sized screen, I can enter the trip of `testdata/example.toml` from scratch, see its rooms, reshuffle, save
  and reload, and all of it is still there. I can also download the plan file, close the tab, open the file in a new
  tab, and find all of it again. (T16)
- I open `testdata/example.toml` with an empty history store, and the app shows the same rooms as
  `roomplan solve testdata/example.toml`. (T14)
- After I check off hotel 1 and remove a student, hotel 1 keeps its rooms, and the later hotels get new rooms without
  that student. (T17)
- A second trip with the same students avoids the saved pairs where it can. (T18)
- Tests cover the calls to the binary and the main flow, the Go checks pass, and `docs/usage.md` explains how to start
  the app. (T20)

## Result

All 20 tasks are done. `mise run web` builds and starts the app, and it prints the address for a phone. See
[Web app](../developer-mise-usage.md#web-app).

Each line of "Done when" has a browser test, on a phone size and on a desktop size. These tests replace check 1. Checks 3,
4 and 5 are done, in Chromium only. Check 2 is open: nobody has used the app on a real phone yet.

### What changed from this plan

- `validate` refuses a student or a hotel without a name. The CLI accepted both, and the app did not.
- `--from n` marks the hotels before `n` as stayed in the exported plan file.
- `saved_as` is also set when `solve` finds exactly these rooms in the history store.
- A stayed hotel has the button "Change this hotel" on the Hotels step. Without it, an opened plan file with a wrong
  finished stay has no way out, because the Rooms step then shows the problem and not the checkbox.
- `mise run web` starts `web/start.ts` and not `node build`, because adapter-node prints only `http://0.0.0.0:3000`.
- Each worker of the browser tests starts its own app with its own history store. With one shared app, a save in one test
  changes the rooms of another test.
- The file dialog for a plan file shows all files, because iOS can refuse to select a `.toml` file.

### What in the design did not work in real use

- "Save these rooms" sounds like a save of the trip, but it writes only the history store. The text after a save now also
  says to download the plan file. The two saves are still easy to confuse.
- The design has no place for the plan file except the text at the foot of the Rooms step. The header now has the
  download and a menu.
- A bed on a phone shows about 12 characters of a name. Two students with the same long first name look the same there.
  The panel with the roommates shows the full name.
- The design lets a new trip have the month and the name of an earlier trip. A save then replaces the earlier trip, and
  the app does not ask. `docs/usage.md` has a warning.
- Each reshuffle gives the plan file a new name, so a teacher can collect many files for one trip.
- The steppers of the prototype never stop. In the app they stop at 1 and at 99.

## Not in this pass

- Access control. The app listens on `0.0.0.0` with no login.
- A warning before the tab closes with changes that are not downloaded.
- A view of the history store: the list of saved trips, and the pairs of earlier trips.
- A plan file name without the seed. Each reshuffle gives the download a new name.
- HTTPS, and a start on Windows.

## Checks

For each task:

- T1 to T5: `mise run test`, `mise run lint_only` and `mise run check_wasm`
- From T6: `mise run web_lint_only` and `mise run web_test`
- From T8: `mise run web_test_browser`

By hand, in T20:

1. Do the five lines of "Done when" in a browser window of 390 by 844.
2. Do the first line again on a real phone, with the address that `mise run web` prints.
3. Compare each screen with its artboard at 390 px and at 1280 px.
4. Use each step with the keyboard only.
5. Solve the downloaded plan file with `roomplan solve`, and compare the rooms with the screen.

At the end, `mise run test_everything`.

## Sources

Read on 2026-12-29.

- SvelteKit, Node servers: <https://svelte.dev/docs/kit/adapter-node>. The built app listens on `0.0.0.0` and port 3000,
  and it takes `https` as the protocol without `ORIGIN` or `PROTOCOL_HEADER`.
- SvelteKit, configuration: <https://svelte.dev/docs/kit/configuration>. The origin check covers form posts, and it runs
  only in production.
- SvelteKit 3, migration: <https://svelte.dev/docs/kit/migrating-to-sveltekit-3>. The config is in `vite.config.js`, and
  `#lib` replaces `$lib`.
- SvelteKit, remote functions: <https://svelte.dev/docs/kit/remote-functions>. They are experimental, so the app does
  not use them.
- The `sv` CLI: <https://svelte.dev/docs/cli/sv-create> and <https://svelte.dev/docs/cli/sv-add>
- Svelte, tests: <https://svelte.dev/docs/svelte/testing>. A test file with `.svelte` in its name can use runes.
- Tailwind CSS 4 with SvelteKit: <https://tailwindcss.com/docs/installation/framework-guides/sveltekit>. Theme variables:
  <https://tailwindcss.com/docs/theme>
- Playwright, the web server of a test run: <https://playwright.dev/docs/test-webserver>. Screen sizes:
  <https://playwright.dev/docs/emulation>
- mise, tasks in TOML: <https://mise.jdx.dev/tasks/toml-tasks.html>. A task can name its own `tools`.
- pnpm, build scripts: <https://pnpm.io/settings/build>
- Node.js releases: <https://github.com/nodejs/Release>. Version 26 is the active LTS line.
- The npm registry, for the versions in "Tools and mise tasks"
