# Roomplan

Roomplan helps a teacher decide which students share a hotel room on a school trip.

This page is a short outline of the project for a reader without a technical background. The detailed plan for
developers is in [`docs/implementation-plan.md`](docs/implementation-plan.md).

## The problem

A class trip often stays at more than one hotel. At each hotel, the teacher wants the students to share a room with
different classmates. The hotels do not help: one has rooms for two, the next has rooms for three.

A teacher who does this by hand needs a lot of time. It is also easy to put the same two students together twice.

## What Roomplan does

- The teacher gives Roomplan the list of students and the rooms of each hotel.
- Roomplan makes a room list for each hotel.
- Roomplan remembers who shared a room before, also on earlier trips. It keeps those students apart when the rooms
  allow it.
- If the teacher does not like a room list, Roomplan makes a different one.
- When a room list is good, the teacher saves it. Only a saved room list goes into the memory of Roomplan.
- Each room list has a short code. The same code with the same students and rooms always gives the same room list, so
  the teacher can get a room list back later.

## An example

A teacher travels with 21 students and stays at three hotels.

| Hotel | Rooms |
|---|---|
| First hotel | 10 rooms for two students, 1 room for one student |
| Second hotel | 6 rooms for two students, 3 rooms for three students |
| Third hotel | 7 rooms for three students |

We tested the method on this example. No two students shared a room more than once in the three hotels. The answer
came in less than a second.

## How a teacher will use it

1. The teacher puts the names of the students in a spreadsheet, for example Google Sheets. Roomplan supplies a
   template. The teacher can also type the names.
2. Roomplan asks a few questions about the trip and about the rooms of each hotel.
3. Roomplan shows the room lists. The teacher asks for new room lists until one is good.
4. The teacher saves the room lists.

## What we build, and in which order

We build Roomplan in two stages.

### Stage 1: a tool with typed commands

The first version has no windows or buttons. The user types commands. This version is quick to build, and it lets us
test the idea with real trips.

We build it in 10 small steps. Each step gives a part that works and that we can show.

| Steps | What works after these steps |
|---|---|
| 1 to 2 | The tool starts, and it can read and check the file that describes a trip |
| 3 to 4 | The tool makes room lists, shows them, and makes new ones on request |
| 5 to 6 | The tool saves room lists and remembers who shared a room |
| 7 to 8 | The tool reads names from a spreadsheet and guides the teacher through the setup with questions |
| 9 | The teacher can look at the saved room lists and at who shared a room with whom |
| 10 | The teacher can change the plan in the middle of a trip, for example when a student goes home early |

### Stage 2: an app with screens

Later, we add an app that runs in a web browser on the computer of the teacher. The teacher enters students and rooms
on a screen and sees the room lists there. The app uses the tool from stage 1 to make the room lists, so we do not
build that part twice.

## What the first version does not do

- It has no rule to keep groups of students apart, for example boys and girls. The teacher makes one plan for each
  group.
- It does not prove that a repeat is impossible to avoid. It shows each pair of students who share a room again, and
  the teacher can ask for a new room list.

## Privacy

The names of the students stay on the computer of the teacher. Roomplan sends nothing over the internet.

## Status

We are in the planning stage. The repository holds this outline and the plan, and no code yet.
