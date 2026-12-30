# Release ease of use: incremental plan

This plan divides the work into 13 tasks, DX1 to DX13. Each task is one commit that an agent can complete and a
person can review.

## Checklist

- [x] DX0. This plan

The server in Go

- [x] DX1. The three API routes in Go
- [x] DX2. `roomplan_web` starts the server
- [x] DX3. Only this computer can call the server
- [x] DX4. The server serves the files of the web app

The web app without Node.js at run time

- [x] DX5. The web app is static files inside `roomplan_web`

The release

- [x] DX6. `mise run dist` makes the two archives
- [x] DX7. GitHub runs the checks on each pull request
- [x] DX8. A version tag makes a GitHub Release

Homebrew

- [x] DX9. The tap and the formula
- [x] DX10. The release makes the bottle and updates the tap

The guides and the first release

- [x] DX11. The install guide for a teacher
- [x] DX12. The release guide for a developer
- [ ] DX13. Release `v0.1.0`, the check on a clean Mac, and the result

## Context

Today, a person needs a clone of the repository, mise, Go, Node.js and pnpm to use Roomplan. `mise run web` builds the
CLI and the SvelteKit app. It then starts a Node.js server, and that server starts the `roomplan` binary for each
request. A developer can work with this. A teacher who is not a programmer cannot.

After this plan, a teacher with a Mac installs Roomplan with one Homebrew command and starts the web app with one word:

```sh
brew install andxyz/tap/roomplan
roomplan_web
```

A developer releases a version with one tag:

```sh
git tag v0.1.0
git push origin v0.1.0
```

The work has four parts:

1. `roomplan_web`, one Go program that holds the web app and its server. The web app needs no Node.js at run time.
   Its pages already render in the browser only, and its server code only starts `roomplan`. So the pages become
   static files, and the three server routes become Go.
2. A release workflow. On a version tag, GitHub Actions builds `roomplan` and `roomplan_web` and adds them to a
   GitHub Release as two archives.
3. A Homebrew tap, `andxyz/homebrew-tap`, with one formula that installs both programs.
4. Two guides: one for a teacher who installs Roomplan, and one for a developer who releases it.

The first two users have a Mac with Apple silicon. The release has files for macOS on `arm64` only.

Read these before a task:

- `planning/web-ui.md`: the design of the web app and of its server routes.
- `docs/usage.md`: the commands, the history store, and the "Web app" section that DX5 changes.
- `web/src/lib/server/roomplan.ts` and `roomplan.test.ts` in the same folder: the behaviour that DX1 moves to Go.
- `internal/cli/root_test.go`: `runWithInput` runs a command inside the test process. The server does the same.
- "Checked before this plan" in this file: the facts that a prototype and the Homebrew source already prove.

## Design

### The two programs

| Program | Main package | Holds | A build needs |
|---|---|---|---|
| `roomplan` | `cmd/roomplan` | The CLI. This plan does not change it. | Go |
| `roomplan_web` | `cmd/roomplan_web` | The server and the files of the web app | Go, Node.js and pnpm |

- `roomplan_web` does not start `roomplan`. It holds the same packages, so the web app needs only this one file.
- The formula installs both programs, so a teacher can also use the CLI later.

### The server

The package `internal/server` holds the HTTP server. It has the routes of the SvelteKit server of today, with the same
answers, so the pages do not change.

| Route | Does |
|---|---|
| `GET /api/version` | Gives `{"version": "roomplan v0.1.0"}`, with the output of `roomplan version` |
| `POST /api/read` | The body is `{"text": "..."}`. The text goes to `validate - --format json`. |
| `POST /api/rooms` | The body is `{"plan": {...}, "action": "show"}`. The plan goes to `solve - --format json`. |
| `GET` of each other path | Gives a file of the web app. See "The files of the web app". |

The actions of `/api/rooms` are `show`, `reshuffle` (adds `--reroll`) and `save` (adds `--save`). Each call also gets
`--db` with the path of the history store.

- The server starts no other program. It runs each command in the process of the server. The new `cli.Run` builds the
  root command of `internal/cli`, sets the arguments and the standard input, and collects the standard output. The CLI
  code thus stays the only solver and the only code that touches the history store.
- For `/api/rooms`, the server writes the plan of the request as TOML with the new `plan.Write`, and `solve -` reads
  that text. The rules of `plan.Read` then apply to a plan from the browser too.
- An answer is the JSON that the command prints. A failure is status 422 with `{"lines": [...]}`. The lines are the
  lines of the error, without the line `standard input is not a valid plan file:`. `web/src/lib/api.ts` reads this
  form today.
- For a plan with problems that is not a draft, `validate` prints JSON and also fails. The server then sends the JSON
  with status 200, as the Node.js server does.
- The server runs one command at a time, because the history store is one SQLite file.
- A request body is JSON of at most 1 MB.
- A path under `/api/` that is not a route gives status 404.

### The files of the web app

- `@sveltejs/adapter-static` replaces `@sveltejs/adapter-node`. With `fallback: '200.html'`, `pnpm run build` writes
  `web/build` with one page, `200.html`, and the folder `_app` with the scripts, the styles and the fonts. The build has
  30 files and about 350 kB.
- A static build has no place for server code. SvelteKit runs the `init` hook of `web/src/hooks.server.ts` when it
  writes the fallback page, and the build fails while that file exists. So the server files of `web/src` go away in the
  commit that changes the adapter.
- `web/embed.go` puts `web/build` into the program with `//go:embed all:build`. The `all:` prefix is necessary. Without
  it, `embed` leaves out each name that starts with `_`, and all scripts are in `_app`.
- A `go:embed` pattern cannot name a folder above its package. So the Go file is in `web/`, next to `build`.
- `web/embed.go` has the build tag `embed_web`. `web/embed_none.go` has the opposite tag and gives no files. Without the
  tag, `go vet ./...` and `go test ./...` pass on a clone that has no `web/build`, so the Go checks still need Go only.
  The mise tasks that build `roomplan_web` set the tag.

The server gives the files with these rules:

| Request | Answer |
|---|---|
| A path that is a file of the build | The file |
| A path under `/_app/` that is not a file | Status 404 |
| Each other path, for example `/` or `/students` | `200.html`. The SvelteKit router of the page then shows the route. |

A file under `/_app/immutable/` has a hash in its name, so the browser can keep it for a year. For each other file, the
browser asks the server again.

A program without the tag has no files. It answers `GET /` with one sentence that names `mise run web_build`, and its
API still works.

### Who can open the web app

The web app has no login, and the history store holds the names of students.

- `roomplan_web` listens on `127.0.0.1`. Only a browser on the same Mac can open the web app.
- `--host 0.0.0.0` opens the web app to the phones on the same network, as `mise run web` does today. The start then
  prints the address for a phone.
- The server answers only if the `Host` header names `localhost`, an IP address or the host name of the computer.
  Without this rule, a web page from the internet can point its own DNS name at `127.0.0.1` and call the server from the
  browser of the teacher.
- `http.CrossOriginProtection` of Go refuses a `POST` that the page of another site sends.

### The program `roomplan_web`

| Flag | Default | Meaning |
|---|---|---|
| `--host` | `127.0.0.1` | The address to listen on |
| `--port` | `7666` | The port to listen on |
| `--db` | `ROOMPLAN_DB`, or the path below | The file of the history store |
| `--no-open` | Off | Do not open the browser |
| `--version` | | Print the version and stop |

The program reads its flags with the `flag` package of the standard library, so `cobra` stays in `internal/cli` only.

The start prints these lines and opens the address in the default browser, with the `open` command of macOS:

```text
Roomplan is running. Press Ctrl+C to stop it.
On this computer: http://localhost:7666
History store:    /Users/sam/Library/Application Support/roomplan/roomplan.db
```

- The web app runs until the teacher presses Ctrl+C or closes the Terminal window. The formula has no `service` block,
  so nothing runs in the background.
- If the port is in use, the program asks that port for `/api/version`. If Roomplan answers, the program says that
  Roomplan is already running, opens the browser, and stops with exit code 0. A second `roomplan_web` in another window
  is thus not an error. If another program has the port, the message names `--port`.
- Port 7666 spells ROOM on a phone keypad. Port 3000 of the Node.js server is the default of many dev servers.
- The default history store is `roomplan/roomplan.db` in the folder that `os.UserConfigDir` gives. On macOS, this is
  `~/Library/Application Support/roomplan/roomplan.db`. The program makes the folder with access for the user only.
- The CLI keeps its default, `roomplan.db` in the folder of the plan file. `ROOMPLAN_DB` gives both programs one store.
- The store holds names of students, who are usually minors. This is the PIPEDA and GDPR concern of this design. The
  store stays on the Mac of the teacher, also after `brew uninstall`. The install guide says how to delete it.

### The version

- `roomplan version` prints the version that `go build` reads from git. A build of the commit with the tag `v0.1.0`
  prints `roomplan v0.1.0`. A build of another commit prints a pseudo-version. A build with a file that git does not
  know prints a version that ends in `+dirty`.
- So each folder that a build writes must be in `.gitignore`. `/dist/` joins `/bin/` and `web/build`.
- The release workflow fetches the tags, and it stops if `roomplan version` does not print the tag.
- `roomplan_web --version` and the foot of each page show the same version.

### The release assets

`mise run dist` writes these files to `dist/`. They are the assets of a GitHub Release.

| File | Holds |
|---|---|
| `roomplan_darwin_arm64.tar.gz` | The program `roomplan` and the `LICENSE` file |
| `roomplan_web_darwin_arm64.tar.gz` | The program `roomplan_web`, with the web app in it, and the `LICENSE` file |
| `checksums.txt` | The SHA-256 of each archive |

- The repository is public, so Homebrew downloads a release asset without a GitHub token.
- The build uses `GOOS=darwin`, `GOARCH=arm64`, `CGO_ENABLED=0` and `-trimpath`. `roomplan_web` also gets
  `-tags embed_web`. All dependencies are pure Go, so the build needs no C compiler.
- The Go linker signs a `darwin/arm64` program ad hoc. `codesign -dv` shows `adhoc,linker-signed`. This signature is
  enough for a program that Homebrew installs.
- A file that a browser downloads has the quarantine mark of macOS. Gatekeeper then stops a program that Apple did not
  notarize. Homebrew sets no such mark for a formula. So the guides give Homebrew as the only way to install.

### Homebrew

`andxyz/homebrew-tap` is a public repository with `Formula/roomplan.rb` and a `README.md`. `brew` leaves out the
`homebrew-` part of the name, so the formula is `andxyz/tap/roomplan`.

The formula:

- Installs `roomplan` and `roomplan_web`. Its `url` is the archive of `roomplan`, and a `resource` is the archive of
  `roomplan_web`.
- Installs the shell completions of `roomplan`, with `generate_completions_from_executable`.
- Names the licence of the repository, with `license "MIT"`.
- Accepts macOS on Apple silicon only, with `depends_on :macos` and `depends_on arch: :arm64`.
- Tells the teacher in `caveats` to run `roomplan_web`.
- Has a `test do` block that solves a plan of two students, starts `roomplan_web --no-open` on a free port, and reads
  `/api/version`.
- Has a `bottle do` block, which the release workflow adds.

The source of the formula is `packaging/homebrew/roomplan.rb` in this repository. It has placeholders for the version
and for the two checksums. `mise run formula` fills them in, and the release workflow writes the result to the tap. A
change to the formula thus gets a review next to the code that it installs, and nobody edits the tap by hand.

#### Why the formula has a bottle

A bottle is the binary package of Homebrew: an archive that `brew install` only unpacks. Without a bottle, Homebrew
treats an install as a build from source. Before such a build, it checks for Xcode or for the Xcode Command Line Tools,
and it stops if the Mac has neither. It makes this check also for a formula that only copies two finished programs.

A developer has these tools. A teacher usually does not, and the `.pkg` installer of Homebrew does not install them. So
the release workflow packs the two programs into a bottle with `brew bottle`. The teacher then needs nothing from
Apple.

- The workflow builds the bottle on macOS 15. Its tag is `arm64_sequoia`, and Homebrew also uses it on macOS 26 and 27.
- On macOS 14 or older, no bottle fits. Homebrew then installs from the two archives, and it asks for the Command Line
  Tools.
- The bottle is an asset of the same GitHub Release. Homebrew checks its SHA-256 from the formula. For a bottle on
  GitHub Releases, Homebrew has no attestation to check.

#### What the teacher sees

- `brew install andxyz/tap/roomplan` adds the tap by itself. Homebrew then asks one question, "Do you want to proceed
  with the trust change? [y/n]", because the tap is not an official one. The answer `y` trusts this one formula.
- On a Mac without Git, Homebrew first installs its own Git, from a bottle, to fetch the tap.
- `brew update` and then `brew upgrade roomplan` install a later release.

We do not create the tap with `brew tap-new`. Its workflows build bottles from pull requests in the tap, and this plan
builds the bottle in the release workflow of `roomplan`.

### The release workflow

`.github/workflows/release.yml` runs when a developer pushes a tag that starts with `v`:

1. Run the checks: `mise run test_everything`.
2. Run `mise run dist`, and compare `roomplan version` with the tag.
3. Create the GitHub Release of the tag with the two archives, `checksums.txt` and generated release notes.
4. Run `mise run formula`, which writes `dist/roomplan.rb`.
5. Install that formula from the release with `brew install --build-bottle`, and run `brew test`.
6. Make the bottle with `brew bottle`, add it to the release, and let `brew bottle --merge --write` add the `bottle do`
   block to the formula.
7. Push the formula to `andxyz/homebrew-tap`.

```mermaid
flowchart LR
    dev["Developer pushes the tag v0.1.0"] --> wf["release.yml in andxyz/roomplan"]
    wf --> rel["Release v0.1.0: two archives, one bottle"]
    wf --> tap["andxyz/homebrew-tap: Formula/roomplan.rb"]
    tap -- "formula" --> brew["brew install andxyz/tap/roomplan"]
    rel -- "bottle" --> brew
    brew --> app["roomplan_web on the Mac of the teacher"]
```

- The workflow runs on `macos-15`, a runner with Apple silicon. It tests the same programs that it publishes, and
  `brew bottle` names a bottle after the macOS that made it. Standard runners are free for a public repository.
- The workflow uses the mise tasks and `gh`. It does not use GoReleaser. GoReleaser deprecated its formula publisher
  in v2.10 and publishes casks in its place. Homebrew puts a cask in quarantine, and an unsigned program then fails the
  Gatekeeper check.
- The token of a workflow cannot write to a second repository. A deploy key of `andxyz/homebrew-tap` with write access
  does this. It has no expiry date, and it gives access to that one repository only. Its private part is the secret
  `HOMEBREW_TAP_DEPLOY_KEY` of `andxyz/roomplan`.
- The workflow pins each action to a commit SHA, with the version in a comment, as the workflow templates of Homebrew
  do. The deploy key can change what `brew` installs, so a moved action tag must not reach it.
- A second run for the same tag replaces the assets and the formula, so a failed run is safe to repeat.

### Tools and mise tasks

| Tool | Version | Reason |
|---|---|---|
| `@sveltejs/adapter-static` | 4.0.2 | The adapter for SvelteKit 3 that writes static files |
| Homebrew | 7.0.24 | The version on the Mac of the developer. Its source gave the facts of "Homebrew". |
| GitHub runner | `macos-15` | The oldest macOS with Apple silicon that GitHub and Homebrew both support |
| `actions/checkout` | v7 | With `fetch-depth: 0`, so that `go build` finds the tag |
| `jdx/mise-action` | v5 | Installs the tools of `mise.toml`. `cache: false` in the release job, as its README says. |

| Task | Does | From |
|---|---|---|
| `build` | Builds `bin/roomplan`, as today. It needs Go only. | |
| `web_build` | Builds the web app to `web/build`, then builds `bin/roomplan_web` with the tag `embed_web` | DX5 |
| `web` | Starts `bin/roomplan_web --host 0.0.0.0 --port 3000`. `PORT` sets another port. | DX5 |
| `web_dev` | Starts `bin/roomplan_web --no-open --port 7667` and the Vite dev server, which sends `/api` to it | DX5 |
| `web_test_browser` | Runs Playwright on `bin/roomplan_web` | DX5 |
| `dist` | Builds the release assets to `dist/` | DX6 |
| `formula` | Writes the formula of the built version to `dist/roomplan.rb` | DX9 |

- `mise run web` keeps port 3000 and the network address, so the phone flow of `docs/usage.md` stays. It also does not
  collide with an installed Roomplan on port 7666.
- `web` and `web_dev` set `ROOMPLAN_DB` to `roomplan.db` in the folder of the repository, as today. A developer then
  does not write test trips into the store of the installed app.
- `ROOMPLAN_BIN` and `HOST` go away. No program reads them after DX5.

### Tests

- `internal/server` has tests with `net/http/httptest`. They cover the cases of `web/src/lib/server/roomplan.test.ts`,
  the `Host` rule, the cross-origin rule and the file rules. The file tests use `testing/fstest.MapFS`, so they need no
  build of the web app.
- Some Vitest tests compare the TypeScript code with the CLI: `toTOML`, `nameKey`, `findProblems` and the roster
  readers. They stay. They call `bin/roomplan` through a small helper for tests, because DX5 removes the server module.
- Playwright runs the same 22 tests on two screen sizes. Only `web/e2e/app.ts` changes: it starts `bin/roomplan_web`.
- `brew test` in the release workflow runs the `test do` block of the formula on the programs of the bottle.

## Tasks

Each task is one commit on top of the task before it. The branch builds and passes its checks after each task, so a
review can stop at any of them.

- A task ships something that a person can see or run.
- A task that changes how a person builds, starts or installs Roomplan changes `docs/usage.md` in the same commit.
- The commit message gives the reason for the change. The commit also ticks the box of its task in this file.
- Some tasks have steps "by hand". Only the developer can do them, because they need the GitHub account. An agent
  prepares the commit and then asks the developer for these steps.

### DX1. The three API routes in Go

After this commit, a Go test can read and solve a plan over HTTP, with the answers that the Node.js server gives today.

- `internal/plan/plan.go`: new `(*Plan).Write(w io.Writer)` with the comment line and the TOML. `Save` calls it.
- New `internal/cli/run.go`: `Run(in io.Reader, args ...string) ([]byte, error)`. It executes one command in this
  process and gives its standard output. It discards the notes on standard error.
- New `internal/server/server.go`: the type `Server` with the path of the history store, and its `Handler`. The routes
  and the answers are in "The server".
- New `internal/server/server_test.go`.

Proof:

- `POST /api/read` with `testdata/example.toml` gives 21 students, 3 hotels and no problems.
- A plan with the student `Avery` two times gives status 200 and the problem
  `student "Avery" is in the list more than once`.
- The text `schema = 1\nname = Winter\n` gives status 422, and the first line starts with `toml: line 2`.
- `POST /api/rooms` with the example and `show` gives the rooms of `testdata/example-rooms.toml` and `saved` false. It
  makes no history store.
- `reshuffle` gives another seed of 6 characters.
- `save` gives `saved` true, and `roomplan history list` then has `Winter trip`.
- A third hotel with 18 beds gives status 422 and the one line `hotel "Third hotel" has 18 beds for 21 students`.
- An action that the server does not know gives status 400.

Look at: `Run`, next to `runWithInput` in `internal/cli/root_test.go`.

### DX2. `roomplan_web` starts the server

After this commit, `go run ./cmd/roomplan_web` starts the server on this computer and opens the browser.

- New `cmd/roomplan_web/main.go`: the flags `--port`, `--db`, `--no-open` and `--version`. It calls `server.Start`.
- New `internal/server/start.go`: the path of the history store, the listener on `127.0.0.1`, the lines of the start,
  the `open` command, and the check for a Roomplan that already runs. See "The program `roomplan_web`".
- `GET /` says that this program has no web app in it. The files come with DX4 and DX5.

Proof:

- A test gets the store path from `--db`, then from `ROOMPLAN_DB`, then from the folder of `os.UserConfigDir`.
- A test starts the server on a free port and reads `/api/version`.
- A test with a second server on the same port: a Roomplan gives exit code 0, another program gives the message with
  `--port`.
- By hand: `go run ./cmd/roomplan_web` prints the three lines and opens the browser. A second start in another window
  says that Roomplan is already running.

Look at: the lines of the start, and the message for a port that is in use.

### DX3. Only this computer can call the server

After this commit, the server refuses a request from another computer or from another site, unless `--host` opens it.

- The flag `--host`. With `0.0.0.0`, the start prints one line `On your phone:` for each IPv4 address of the network,
  as `web/start.ts` does today.
- The `Host` rule of "Who can open the web app". A refused request gets status 403 and one sentence.
- `http.NewCrossOriginProtection()` around the routes.

Proof:

- `Host: evil.example:7666` gives status 403. `localhost:7666`, `127.0.0.1:7666`, `192.168.1.20:7666` and the host
  name of the computer pass.
- A `POST` with `Sec-Fetch-Site: cross-site` gives status 403. So does a `POST` with `Origin: https://evil.example` and
  no `Sec-Fetch-Site`.
- By hand, with the default: a second device on the network gets no connection.
- By hand, with `--host 0.0.0.0`: a phone opens the printed address. After DX5, it also gets rooms.

Look at: the `Host` rule and its test table.

### DX4. The server serves the files of the web app

After this commit, the server gives a page for each route of the web app from a folder of files in the program.

- New `web/embed.go` with the tag `embed_web`: `//go:embed all:build` and `Files() fs.FS`, which gives the `build`
  folder. New `web/embed_none.go` without the tag: `Files()` gives nil.
- `internal/server`: the file rules and the cache headers of "The files of the web app". `cmd/roomplan_web` gives
  `web.Files()` to the server.

Proof, with a `fstest.MapFS` that has `200.html` and `_app/immutable/start.js`:

- `GET /` and `GET /students` give the text of `200.html`.
- `GET /_app/immutable/start.js` gives the file, with a cache time of one year.
- `GET /_app/immutable/missing.js` and `GET /api/missing` give status 404.
- With no files, `GET /` gives the sentence about `mise run web_build`, and `/api/version` still answers.
- `go vet ./...` and `go test ./...` pass on a clone that has no `web/build`.

Look at: `web/embed.go`.

### DX5. The web app is static files inside `roomplan_web`

After this commit, `mise run web` starts one Go program, and no Node.js process runs.

- `web/package.json`: `@sveltejs/adapter-static` 4.0.2 replaces `@sveltejs/adapter-node`.
- `web/vite.config.ts`: `adapter({ fallback: '200.html' })`, and `server.proxy` sends `/api` to
  `http://127.0.0.1:7667`.
- These files go away: `web/src/hooks.server.ts`, `web/src/routes/+layout.server.ts`, `web/src/routes/api/`,
  `web/src/lib/server/` and `web/start.ts`.
- `web/src/routes/+layout.ts` keeps `ssr = false` and gets a `load` that calls `GET /api/version`. It gives `version`
  and `missing`, so `+layout.svelte` does not change. Without an answer, the text is the text of `web/src/lib/api.ts`:
  "The Roomplan server gives no answer. Is it still running?"
- The tests of `toTOML` and `nameKey` move from `web/src/lib/server/roomplan.test.ts` to a new
  `web/src/lib/plan.test.ts`. They and `problems.test.ts` call `bin/roomplan validate - --format json` through a new
  helper for tests. The tests of `read`, `solve` and `version` are Go tests since DX1.
- `web/e2e/app.ts` starts `bin/roomplan_web --no-open --port <port> --db <path>`.
- `mise.toml`: the tasks `web_build`, `web`, `web_dev` and `web_test_browser` of "Tools and mise tasks".
- `docs/usage.md`: the section "Web app" names `roomplan_web`, its flags and its default history store. The sentence
  about a server that starts `roomplan` for each request goes away.
- `docs/implementation-plan.md`: its last section says that `roomplan_web` holds the web app.

Proof:

- `mise run test_everything` passes, with all 44 browser tests.
- On a fresh clone, `mise run web` prints the addresses and opens the web app. The process list has no `node`.
- `mise run web_dev`: a change to a `.svelte` file shows in the browser, and the Rooms step gets rooms through the
  proxy.
- A phone on the same network opens the address of `mise run web` and gets rooms.

Look at: the list of removed files, and the diff of `web/e2e/app.ts`.

### DX6. `mise run dist` makes the two archives

After this commit, one command gives the files of a release on a Mac with Apple silicon.

- `mise.toml`: the task `dist`. It depends on `web_build`. It builds both programs to `dist/bin/` with the flags of
  "The release assets", packs each one with the `LICENSE` file into its archive, and writes `checksums.txt` with
  `shasum -a 256`.
- `.gitignore`: `/dist/`.
- `docs/usage.md`: the task, in the table of the developer tasks.

Proof:

- `tar -tzf` shows the program and `LICENSE` in each archive, and `shasum -a 256 -c checksums.txt` passes in
  `dist/`.
- `file dist/bin/roomplan_web` says `Mach-O 64-bit executable arm64`, and `codesign -dv` shows `adhoc`.
- On a clean tree, `dist/bin/roomplan version` has no `+dirty`. With a local tag `v0.9.9` on the commit, it prints
  `roomplan v0.9.9`. Delete the tag after the check.
- `dist/bin/roomplan_web` shows the web app, with fonts and rooms.

Look at: the task `dist` in `mise.toml`.

### DX7. GitHub runs the checks on each pull request

After this commit, a pull request shows if `mise run test_everything` passes.

- New `.github/workflows/checks.yml`. It runs for a pull request, for a push to `main`, and when another workflow calls
  it. One job on `macos-15`: `actions/checkout`, `jdx/mise-action`, then `mise run test_everything`.
- The job has the permission `contents: read` only.

Proof: the pull request of this commit shows the check, and the check passes. A commit with a failing Go test makes it
fail. Do not merge that commit.

Look at: the run time of the job, and the log of the mise step.

### DX8. A version tag makes a GitHub Release

After this commit, a pushed tag `v0.0.1` gives a release page with the two archives.

- New `.github/workflows/release.yml` for tags that start with `v`. It calls `checks.yml`. Its job `release` then does
  steps 2 and 3 of "The release workflow".
- The job has the permission `contents: write`. It creates the release with `gh release create`, with the flags
  `--generate-notes` and `--verify-tag`.

Proof:

- Push the tag `v0.0.1`. The release page has `roomplan_darwin_arm64.tar.gz`, `roomplan_web_darwin_arm64.tar.gz` and
  `checksums.txt`.
- Download one archive with `curl -L`, because a browser sets the quarantine mark. `./roomplan version` prints
  `roomplan v0.0.1`.
- A tag on a commit with a failing test gives no release.

Look at: the release page, and the step that compares the version with the tag.

### DX9. The tap and the formula

After this commit and its steps by hand, `brew install andxyz/tap/roomplan` installs both programs on a Mac that has
the Command Line Tools.

- New `packaging/homebrew/roomplan.rb`: the formula of "Homebrew", with the placeholders `@VERSION@`,
  `@SHA256_ROOMPLAN@` and `@SHA256_ROOMPLAN_WEB@`, and without a `bottle do` block.
- New `tools/formula.sh <version>`. It reads the checksums from `dist/checksums.txt` and writes `dist/roomplan.rb`.
- New mise task `formula`. It gives the script the version that `dist/bin/roomplan version` prints.

By hand, by the developer:

1. Run `gh repo create andxyz/homebrew-tap --public --add-readme`.
2. Run `gh release download v0.0.1 --dir dist --clobber`, then `tools/formula.sh 0.0.1`. A new local build does not
   work here, because each build of the web app gives other bytes and thus other checksums.
3. Commit `dist/roomplan.rb` as `Formula/roomplan.rb` in the tap, and push.

Proof, on the Mac of the developer:

- `brew install andxyz/tap/roomplan` adds the tap, asks the trust question, and installs. `roomplan version` prints
  `roomplan v0.0.1`, and `roomplan_web` opens the web app.
- `brew test andxyz/tap/roomplan` and `brew style andxyz/tap/roomplan` pass.
- `roomplan <Tab>` completes the commands in a new shell.

Look at: `packaging/homebrew/roomplan.rb`.

### DX10. The release makes the bottle and updates the tap

After this commit, a pushed tag changes the tap with no step by hand, and the formula has a bottle.

By hand, by the developer, one time:

```sh
ssh-keygen -t ed25519 -N "" -C "roomplan release" -f tap_deploy_key
gh repo deploy-key add tap_deploy_key.pub --repo andxyz/homebrew-tap --allow-write --title "roomplan release"
gh secret set HOMEBREW_TAP_DEPLOY_KEY --repo andxyz/roomplan < tap_deploy_key
rm tap_deploy_key tap_deploy_key.pub
```

- `.github/workflows/release.yml`: steps 4 to 7 of "The release workflow".
- The workflow adds the tap with `brew tap andxyz/tap`, and copies `dist/roomplan.rb` to
  `$(brew --repository andxyz/tap)/Formula/`. It then runs `brew install --build-bottle`, `brew test`,
  `brew bottle --json --root-url <address of the release>` and `brew bottle --merge --write --no-commit`.
- `brew bottle` writes `roomplan--0.0.2.arm64_sequoia.bottle.tar.gz`, with two hyphens. Homebrew downloads
  `roomplan-0.0.2.arm64_sequoia.bottle.tar.gz`, with one. The workflow renames the file before `gh release upload`.
- A second `actions/checkout` gets `andxyz/homebrew-tap` with `ssh-key`. The workflow copies the formula with its
  `bottle do` block there, commits it as `roomplan 0.0.2`, and pushes.

Proof:

- Push the tag `v0.0.2`. The release has the bottle. The tap has a new commit, and its formula has a `bottle do` block
  with `root_url` and `arm64_sequoia`.
- On the Mac of the developer, `brew update` and `brew upgrade roomplan` print
  `Pouring roomplan--0.0.2.arm64_sequoia.bottle.tar.gz`.
- A second run of the workflow for `v0.0.2` passes and leaves one release and one formula.

Look at: the commit in the tap.

### DX11. The install guide for a teacher

After this commit, a person who is not a programmer can install, start, update and remove Roomplan from one page.

- New `docs/install.md`, with these parts:
  1. What you need: a Mac with Apple silicon, macOS 15 or later, and the password of the Mac.
  2. Install Homebrew: download `Homebrew.pkg` from <https://github.com/Homebrew/brew/releases/latest>, open it, and
     follow its steps. Then open a new Terminal window.
  3. Install Roomplan: paste `brew install andxyz/tap/roomplan`, and press `y` at the trust question.
  4. Start Roomplan: type `roomplan_web`. The browser opens. Close the Terminal window to stop Roomplan.
  5. Get a new version: `brew update`, then `brew upgrade roomplan`.
  6. Remove Roomplan: `brew uninstall roomplan`. Delete the folder `~/Library/Application Support/roomplan` to delete
     the saved rooms and the names in them.
  7. If something goes wrong: `command not found: brew`, a port that is in use, and a macOS older than 15.
- `README.md`: a section "Install" with the two commands and a link to the guide.
- The `README.md` of the tap: the same two commands and the link.
- `docs/usage.md`: the section "Build" says that Homebrew is the install for a user, and mise is for a developer.

Proof: a person who did not write the guide follows it on a Mac and needs no other help.

Look at: `docs/install.md` in the GitHub view, on a phone.

### DX12. The release guide for a developer

After this commit, a developer who is new to the repository can release a version and repair a bad release.

- New `docs/releasing.md`:
  - Release: choose the version, tag the commit on `main`, push the tag, and watch the workflow.
  - The parts: the two workflows, the secret `HOMEBREW_TAP_DEPLOY_KEY`, the tap, and the source of the formula.
  - A failed run: read the log, correct the cause, and run the workflow again for the same tag.
  - A bad release: delete the release and its tag, and revert the commit in the tap. A teacher who has the bad version
    gets the earlier one back with `brew update` and `brew reinstall roomplan`.
  - Try a change to the formula before a release: download the assets of the last release, run `tools/formula.sh` for
    that version, copy `dist/roomplan.rb` to the local tap, and run `brew reinstall --build-from-source` and
    `brew test`. A formula for a version without a release cannot download its archives.
  - Replace the deploy key: the four commands of DX10.

Proof: the developer releases `v0.0.3` with the guide only and removes it again with the guide only. The tap is then
back at `v0.0.2`, and `brew reinstall roomplan` on the Mac of the developer gives `v0.0.2` again.

Look at: the part about a bad release.

### DX13. Release `v0.1.0`, the check on a clean Mac, and the result

After this commit, the work is ready for a review, and a teacher has Roomplan.

- Push the tag `v0.1.0`.
- Then delete the trial releases `v0.0.1` and `v0.0.2` and their tags. The tap must first name `v0.1.0`, because its
  formula downloads from the release that it names.
- Do the checks by hand of "Checks".
- This file gets a "Result" section: how the install went on the clean Mac, what changed from this plan, and what in
  the design did not work in real use.

Proof: each line of "Done when" has a test or a check by hand.

Look at: the "Result" section.

## Done when

- On a Mac with no Homebrew and no developer tools, the steps of `docs/install.md` end with the web app in the browser.
  (DX13)
- A pushed tag gives a release with the two archives and the bottle, and a formula in the tap, with no other step.
  (DX10)
- `brew update` and `brew upgrade roomplan` move an installed Roomplan to the next release. (DX10)
- `mise run web` starts no Node.js process, and `mise run test_everything` passes. (DX5)
- With its defaults, the web app answers the Mac that runs it and no other device. (DX3)

## Result

DX1 to DX12 have their commits. DX13 is open. No workflow has run on GitHub yet, and the tap does not exist yet.

These steps are left, and only the developer can do them:

1. Merge the pull request. Its check is the proof of DX7.
2. Do "Set up the tap one time" of [`docs/releasing.md`](../docs/releasing.md).
3. Push the tag `v0.1.0`. This is the proof of DX8, DX9 and DX10. The workflow writes the first formula too, so the tap
   needs no formula by hand, and the trial releases `v0.0.1` to `v0.0.3` are not necessary.
4. Do the checks by hand of "Checks", on the Mac of the teacher.

### What changed from this plan

- `mise run web_dev` builds its own program, `bin/roomplan_web_dev`, so that it needs no build of the pages.
- The proxy of the dev server keeps the `Host` header. With the short form of `server.proxy`, a phone on the dev server
  gets status 403.
- The `Host` rule also accepts the `.local` name of the computer.
- The release workflow also writes the `README.md` of the tap.
- One browser test needed a change. It passed only while the server was slow.

### What a test on macOS 27 showed

A throwaway tap and a local file server took the place of GitHub. The formula installed both programs, `brew test` and
`brew style` passed, `brew bottle` made a bottle, an install from this bottle worked, and `brew upgrade roomplan` moved to
the next version. The Mac had the Command Line Tools, so the install without them is not proved.

## Not in this pass

- A signature and a notarization from Apple. They need the Apple Developer Program. Without them, a program from a
  browser download does not start.
- Programs for a Mac with an Intel processor, for Linux and for Windows.
- A start at login with `brew services`, and an icon to double-click.
- A bottle on GitHub Packages with an attestation that `brew` verifies.
- A note in the web app when a later release exists.
- A login for the web app. `--host 0.0.0.0` stays for a network that the teacher trusts.
- A copy of the history store for safety.
- A file with the licence notices of the Go modules and of the two fonts that are inside the programs. The BSD and
  Apache-2.0 licences of some modules ask for their notice in a copy in binary form.

## Checks

For each task:

- DX1 to DX4: `mise run test`, `mise run lint_only` and `mise run check_wasm`
- From DX5: `mise run test_everything`
- From DX7: the check of the pull request on GitHub

By hand, in DX13:

1. Follow `docs/install.md` on a Mac that has no Homebrew and no Xcode Command Line Tools. The Mac of the teacher is
   such a Mac, and so is a new macOS virtual machine.
2. On that Mac, enter the trip of `testdata/example.toml`, save the rooms, stop `roomplan_web`, start it again, and
   start a new trip with the same students. The new rooms avoid the saved pairs.
3. Start `roomplan_web` in a second Terminal window. It opens the browser and stops.
4. Release `v0.1.1` with a small change. `brew update` and `brew upgrade roomplan` on that Mac give the new version at
   the foot of the page.

## Checked before this plan

A prototype in a scratch folder proved these facts on 2026-12-30, with Go 1.27.5 on macOS 27.2. No commit holds it.

- The static build of `web/` with `@sveltejs/adapter-static` 4.0.2 gives `200.html` and `_app/`. It fails while
  `web/src/hooks.server.ts` exists.
- A Go server with the design of this plan passes all 44 browser tests. Only `web/e2e/app.ts` changed.
- `roomplan` is 12 MB, and `roomplan_web` with the web app is 17 MB.
- `//go:embed all:build` holds `_app/`. Without `all:`, it holds `200.html` only.
- With the tag in `web/embed.go`, `go vet ./...` passes without `web/build`. With `-tags embed_web`, it fails there
  with `pattern all:build: no matching files found`.
- The version text is `v0.1.0` on a tagged commit, also with ignored build folders. It is `v0.1.0+dirty` with one file
  that git does not know, and `(devel)` with `-buildvcs=false`.
- `codesign -dv` shows `adhoc,linker-signed` for a program from `go build`.
- A request with another `Host` gets status 403, and so does a `POST` with `Sec-Fetch-Site: cross-site`.

The source of Homebrew 7.0.24 on the Mac of the developer gave these facts:

- `formula_installer.rb` raises `UnbottledError` for a formula without a bottle when the Mac has no developer tools.
- `trust/taps.rb` asks the trust question for a fully qualified formula, and trusts it without a question when no
  terminal is there.
- `extend/os/mac/utils/bottles.rb` uses a bottle of an older macOS on a newer macOS.
- `utils/git.rb` installs the `git` formula when the Mac has no Git.
- Only the cask code sets the quarantine mark.
- The `.pkg` installer needs Apple silicon and macOS 15. It writes `/etc/paths.d/homebrew`, so a new Terminal window
  finds `brew`. It does not install the Command Line Tools.

The Homebrew steps of DX9 and DX10 came from the docs and the source of Homebrew. "Result" says which of them a test
proved later.

## Sources

Read on 2026-12-30.

- Homebrew, taps: <https://docs.brew.sh/How-to-Create-and-Maintain-a-Tap>. Trust: <https://docs.brew.sh/Tap-Trust>
- Homebrew, bottles: <https://docs.brew.sh/Bottles>. The formula DSL: <https://docs.brew.sh/Formula-Cookbook>
- Homebrew, install: <https://docs.brew.sh/Installation>. Supported systems: <https://docs.brew.sh/Support-Tiers>
- Homebrew, casks and Gatekeeper: <https://docs.brew.sh/Homebrew-Security-and-Supply-Chain>
- Homebrew 6.0.0 and 7.0.0: <https://brew.sh/2026/06/11/homebrew-6.0.0/> and
  <https://brew.sh/2026/09/13/homebrew-7.0.0/>
- GoReleaser, deprecations: <https://goreleaser.com/deprecations/>. Casks and quarantine:
  <https://goreleaser.com/customization/homebrew_casks/>
- Go, `embed`: <https://pkg.go.dev/embed>. The version from the tag: <https://go.dev/doc/go1.24>
- Go, `CrossOriginProtection` and the `Host` field of a request: <https://pkg.go.dev/net/http>
- Go 1.27 needs macOS 13 or later: <https://go.dev/doc/go1.27>
- SvelteKit, single-page apps: <https://svelte.dev/docs/kit/single-page-apps>. The static adapter:
  <https://svelte.dev/docs/kit/adapter-static>
- Vite, `server.proxy`: <https://vite.dev/config/server-options>
- GitHub, runner images: <https://github.com/actions/runner-images>. Deploy keys:
  <https://docs.github.com/en/authentication/connecting-to-github-with-ssh/managing-deploy-keys>
- GitHub, the token of a workflow: <https://docs.github.com/en/actions/concepts/security/github_token>
- `gh release create`: <https://cli.github.com/manual/gh_release_create>
- `actions/checkout`: <https://github.com/actions/checkout>. `jdx/mise-action`: <https://github.com/jdx/mise-action>
- The npm registry, for the version of `@sveltejs/adapter-static`
