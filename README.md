# Roomplan

Roomplan decides which students share a hotel room on a school trip. It remembers who roomed together before, so
students keep getting new roommates from hotel to hotel.

![Roomplan puts 21 students into the rooms of three hotels](docs/roomplan-solve.gif)

## Install

You need a Mac with an Apple chip (M1 or later) and macOS 15 or later.

1. Install Homebrew, if you do not have it: download and open
   [Homebrew.pkg](https://github.com/Homebrew/brew/releases/latest/download/Homebrew.pkg).
2. Open the Terminal app, paste this line and press Enter. Press `y` when Homebrew asks if it can trust Roomplan.

   ```sh
   brew install andxyz/tap/roomplan
   ```

3. Start Roomplan. It opens in your browser.

   ```sh
   roomplan_web
   ```

To get a new version later, run `brew update && brew upgrade roomplan`.

The [install guide](docs/install.md) explains each step for a person who is not a programmer. It also says how to remove
Roomplan and what to do if something goes wrong.

## Use

Roomplan has two programs, and both use the same plan files:

| Program | Use |
|---|---|
| `roomplan_web` | The web app, on a computer or on a [phone](docs/usage.md#use-the-app-on-a-phone) |
| `roomplan` | The program for the command line. `roomplan setup` asks for the trip, and `roomplan solve` gives the rooms. |

[Roomplan usage](docs/usage.md) describes both. A developer can also [build](docs/usage.md#build) Roomplan from the code
and [release](docs/releasing.md) a new version.

<img src="docs/roomplan-web.png" width="300" alt="The rooms of the first hotel on a phone, with the roommates of Kai">

## The problem

A class trip often stays at more than one hotel. At each hotel, the teacher wants the students to share a room with
different classmates. The hotels do not help: one has rooms for two, the next has rooms for three.

A teacher who does this by hand needs a lot of time. It is also easy to put the same two students together twice.

## License

Roomplan uses the [MIT License](LICENSE).
