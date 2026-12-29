# Solver verification

The solver of `roomplan` is a heuristic. It reports the lowest cost that it found, and it cannot prove that a repeated
pair is necessary. So a second solver checks it:
[OR-Tools CP-SAT](https://developers.google.com/optimization/cp/cp_solver). CP-SAT is a general solver from Google that
can prove a minimum. The two solvers share no code.

## Run the check

```shell
mise run verify_solver
```

The task needs a network connection the first time, because `uv` then downloads Python and OR-Tools. On an Apple M4 it
takes about 4 minutes. It prints each hotel that has a repeated pair, and it writes
`internal/solver/testdata/verified.json`. Run it after each change of `solver.Version` or of `cases.json`, and commit
the new file.

`mise run test` does not need Python. `TestCases` compares the solver with the saved costs, and it fails if the cost of
a hotel is higher than its saved cost.

## Cases

`internal/solver/testdata/cases.json` holds 100 trips with 20 to 40 students and 2 to 10 hotels. `10x2 1x1` means 10
rooms of 2 and 1 room of 1.

## Method

`tools/verify_solver.py` sends each trip to `roomplan solve - --format json --no-history` and reads the JSON output.

First it counts again. Each student must have one bed in each hotel, the rooms must be the rooms of the plan, and the
repeated pairs must be the pairs that the rooms show.

Then it looks for the minimum cost. One trip is too large for an exact answer, so CP-SAT gets one hotel at a time:

1. The script counts how many times each pair met in the hotels before this one.
2. It lists each group of students that can share a room. A group that costs more than all the rooms of `roomplan`
   together cannot be part of a cheaper answer, so the script leaves it out.
3. CP-SAT chooses groups so that each student is in exactly one group and the groups fit in the rooms. It looks for
   the lowest total cost.

A hotel without a repeated pair has cost 0. No rooms can cost less, so CP-SAT does not run for it.

CP-SAT has a limit on its work for each hotel. The limit is not in seconds, so a slow computer or a laptop that sleeps
gets the same limit.

Each run starts with two small problems that have a known answer. If CP-SAT gives a different answer, the script stops.

## Results

`verified.json` has three lists for each trip, with one number per hotel:

| List | Meaning |
|---|---|
| `cost` | The cost of the rooms from `roomplan` |
| `best` | The lowest cost that either solver found |
| `bound` | CP-SAT proved that no rooms cost less than this |

The report of the task uses three words for a hotel with a repeated pair:

| Word | Meaning |
|---|---|
| `proven` | `cost` is the minimum |
| `gap` | CP-SAT found cheaper rooms |
| `open` | CP-SAT found no cheaper rooms, but it reached its limit before it had a proof |

These are the results for solver version 1. "Minimum" and "Not minimum" count the hotels that have a repeated pair.

| Family | Rooms | Cases | Hotels | No repeat | Minimum | Not minimum |
|---|---|---|---|---|---|---|
| `twos` | Rooms of 2 | 10 | 64 | 64 | 0 | 0 |
| `threes` | Rooms of 3 | 20 | 154 | 144 | 10 | 0 |
| `fours` | Rooms of 4 | 30 | 219 | 172 | 37 | 10 |
| `mixed` | A different mix at each hotel | 25 | 195 | 172 | 17 | 6 |
| `spare` | More beds than students | 15 | 107 | 101 | 2 | 4 |
| Total | | 100 | 739 | 653 | 66 | 20 |

CP-SAT proved the minimum of all 86 hotels that have a repeated pair. `roomplan` is at the minimum in 719 of the 739
hotels.

In the other 20 hotels, cheaper rooms exist. The cost is 1 too high in 19 of them and 2 too high in one. A minimum of 0
means that rooms without a repeated pair exist. That is true for 7 of the 20 hotels.

| Case | Students | Hotel | Cost | Minimum |
|---|---|---|---|---|
| `fours-10` | 26 | 8 | 9 | 8 |
| `fours-12` | 28 | 6 | 1 | 0 |
| `fours-13` | 28 | 8 | 11 | 10 |
| `fours-15` | 30 | 7 | 2 | 1 |
| `fours-20` | 33 | 8 | 3 | 2 |
| `fours-26` | 37 | 8 | 1 | 0 |
| `fours-26` | 37 | 9 | 2 | 1 |
| `fours-28` | 39 | 9 | 1 | 0 |
| `fours-29` | 39 | 9 | 1 | 0 |
| `fours-30` | 40 | 9 | 1 | 0 |
| `mixed-05` | 23 | 9 | 1 | 0 |
| `mixed-06` | 24 | 9 | 11 | 10 |
| `mixed-08` | 26 | 7 | 2 | 1 |
| `mixed-08` | 26 | 8 | 3 | 2 |
| `mixed-08` | 26 | 9 | 11 | 10 |
| `mixed-22` | 38 | 10 | 1 | 0 |
| `spare-06` | 27 | 8 | 3 | 2 |
| `spare-06` | 27 | 9 | 3 | 2 |
| `spare-08` | 30 | 10 | 2 | 1 |
| `spare-10` | 33 | 10 | 3 | 1 |

The solver stops its search after 200 restarts, and for most of these hotels that is too early. The 20 hotels are in 16
trips. A test build with 20,000 restarts found the minimum at the first of these hotels in 15 of the 16 trips. The
exception is `fours-29`.

## Limits

The check proves the minimum of one hotel, after the rooms that `roomplan` chose for the hotels before it. It does not
prove the minimum of the full trip. Other rooms at hotel 1 can sometimes prevent a repeat at hotel 9.
