# /// script
# requires-python = ">=3.12,<3.15"
# dependencies = ["ortools==9.15.6755"]
# ///
"""Check the outcomes of `roomplan solve` with OR-Tools CP-SAT. See docs/planning/solver-verification.md."""

import json
import math
import subprocess
import sys
from itertools import combinations
from pathlib import Path

from ortools.sat.python import cp_model

ROOT = Path(__file__).resolve().parent.parent
TESTDATA = ROOT / "internal/solver/testdata"
WORK_PER_HOTEL = 60  # in CP-SAT deterministic time, about one second per unit, so a slow computer gets the same limit


def room_sizes(hotel):
    sizes = []
    for rooms in hotel.split():
        count, size = map(int, rooms.split("x"))
        sizes += [size] * count
    return sizes


def student_names(case):
    return [f"Student {n:02}" for n in range(1, case["students"] + 1)]


def solve_with_roomplan(case):
    plan = [
        "schema = 1",
        f'name = "{case["name"]}"',
        'month = "2027-01"',
        f'seed = "{case["seed"]}"',
        f"students = {json.dumps(student_names(case))}",
    ]
    for position, hotel in enumerate(case["hotels"], 1):
        plan += ["[[hotels]]", f'name = "Hotel {position}"']
        for rooms in hotel.split():
            count, size = rooms.split("x")
            plan += ["[[hotels.rooms]]", f"size = {size}", f"count = {count}"]
    command = [ROOT / "bin/roomplan", "solve", "-", "--format", "json", "--no-history"]
    done = subprocess.run(command, input="\n".join(plan), capture_output=True, text=True)
    if done.returncode != 0:
        sys.exit(f"{case['name']}: roomplan failed: {done.stderr}")
    return json.loads(done.stdout)


def recount(case, outcome):
    """Return the problems of an outcome and, for each hotel, its cost and how often each pair met before it."""
    names = student_names(case)
    index = {name: i for i, name in enumerate(names)}
    met = [[0] * len(names) for _ in names]
    problems, hotels = [], []
    if len(outcome["hotels"]) != len(case["hotels"]):
        problems.append(f"{len(outcome['hotels'])} hotels, but the plan has {len(case['hotels'])}")
    for position, (planned, hotel) in enumerate(zip(case["hotels"], outcome["hotels"]), 1):
        rooms = hotel["rooms"]
        if sorted(room["size"] for room in rooms) != sorted(room_sizes(planned)):
            problems.append(f"hotel {position}: the rooms are not the rooms of the plan")
        if any(len(room["students"]) > room["size"] for room in rooms):
            problems.append(f"hotel {position}: a room has more students than beds")
        if sorted(name for room in rooms for name in room["students"]) != names:
            problems.append(f"hotel {position}: a student is missing or has two beds")
            break
        pairs = [tuple(sorted(pair)) for room in rooms for pair in combinations(room["students"], 2)]
        before = [row[:] for row in met]
        repeats = {}
        for a, b in pairs:
            i, j = index[a], index[b]
            if before[i][j]:
                repeats[a, b] = before[i][j]
            met[i][j] += 1
            met[j][i] += 1
        reported = [(tuple(sorted(r["students"])), r["times_before"]) for r in hotel["repeats"]]
        if sorted(reported) != sorted(repeats.items()):
            problems.append(f"hotel {position}: the reported repeats are not the repeats in the rooms")
        hotels.append((sum(times**2 for times in repeats.values()), before))
    return problems, hotels


def possible_groups(met, sizes, ceiling):
    """List each group of students that can share a room at a cost of at most the ceiling."""
    groups = []

    def extend(group, cost):
        if len(group) in sizes:
            groups.append((group, cost))
        if len(group) == max(sizes):
            return
        for student in range(group[-1] + 1 if group else 0, len(met)):
            new_cost = cost + sum(met[student][other] ** 2 for other in group)
            if new_cost <= ceiling:
                extend((*group, student), new_cost)

    extend((), 0)
    return groups


def cheapest_rooms(met, beds, ceiling):
    """Return the lowest cost that CP-SAT found, or None, and the cost that it proved no rooms can beat."""
    no_spare_beds = sum(beds) == len(met)
    sizes = set(beds) if no_spare_beds else set(range(1, max(beds) + 1))
    model = cp_model.CpModel()
    groups = [(group, cost, model.new_bool_var("")) for group, cost in possible_groups(met, sizes, ceiling)]
    choices = [[] for _ in met]
    for group, _, chosen in groups:
        for student in group:
            choices[student].append(chosen)
    for chosen in choices:
        model.add_exactly_one(chosen)
    for size in range(1, max(beds) + 1):
        model.add(sum(chosen for group, _, chosen in groups if len(group) >= size) <= sum(b >= size for b in beds))
    model.minimize(sum(cost * chosen for _, cost, chosen in groups if cost))
    solver = cp_model.CpSolver()
    solver.parameters.max_deterministic_time = WORK_PER_HOTEL
    status = solver.solve(model)
    if status in (cp_model.INFEASIBLE, cp_model.MODEL_INVALID):
        raise ValueError(f"CP-SAT says {solver.status_name(status)}, but roomplan found rooms with cost {ceiling}")
    found = round(solver.objective_value) if status in (cp_model.OPTIMAL, cp_model.FEASIBLE) else None
    return found, max(0, math.ceil(solver.best_objective_bound - 1e-6))


def check_known_answers():
    met_once = [[int(a != b) for b in range(4)] for a in range(4)]
    same_room = [[int(a != b and a // 3 == b // 3) for b in range(6)] for a in range(6)]
    for met, beds in ((met_once, [2, 2]), (same_room, [3, 3])):
        answer = cheapest_rooms(met, beds, ceiling=6)
        if answer != (2, 2):
            sys.exit(f"The check is wrong: {len(met)} students in rooms {beds} gave {answer}, not (2, 2)")


def main():
    check_known_answers()
    cases = json.loads((TESTDATA / "cases.json").read_text())
    versions, verified, failed = set(), {}, False
    report = {"proven": [], "gap": [], "open": []}
    for case in cases:
        outcome = solve_with_roomplan(case)
        versions.add(outcome["solver_version"])
        problems, hotels = recount(case, outcome)
        for problem in problems:
            print(f"{case['name']}: {problem}", file=sys.stderr)
        if problems:
            failed = True
            continue
        numbers = {"cost": [], "best": [], "bound": []}
        for position, (cost, met) in enumerate(hotels, 1):
            best = bound = cost
            if cost > 0:
                found, bound = cheapest_rooms(met, room_sizes(case["hotels"][position - 1]), cost)
                best = cost if found is None else min(cost, found)
                result = "gap" if best < cost else "proven" if bound == cost else "open"
                line = f"{case['name']} hotel {position}: cost {cost}, best {best}, bound {bound}"
                report[result].append(line)
                print(f"{result:7}{line}", flush=True)
            for key, number in (("cost", cost), ("best", best), ("bound", bound)):
                numbers[key].append(number)
        verified[case["name"]] = numbers
    if failed:
        sys.exit(1)

    hotels = sum(len(case["hotels"]) for case in cases)
    print(f"\n{len(cases)} cases, {hotels} hotels, {hotels - sum(map(len, report.values()))} with no repeated pair")
    for result, meaning in (
        ("proven", "no cheaper rooms exist"),
        ("gap", "cheaper rooms exist"),
        ("open", "CP-SAT found no cheaper rooms, but it did not prove that there are none"),
    ):
        print(f"{result}: {len(report[result])} hotels, {meaning}")
        if result != "proven":
            print("".join(f"  {line}\n" for line in report[result]), end="")

    rows = ",\n".join(f"    {json.dumps(name)}: {json.dumps(numbers)}" for name, numbers in verified.items())
    text = f'{{\n  "solver_version": {versions.pop()},\n  "cases": {{\n{rows}\n  }}\n}}\n'
    (TESTDATA / "verified.json").write_text(text)


if __name__ == "__main__":
    main()
