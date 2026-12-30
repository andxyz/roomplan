# Roomplan

Roomplan decides which students share a hotel room on a school trip. It remembers who roomed together before, so
students keep getting new roommates from hotel to hotel.

![Roomplan puts 21 students into the rooms of three hotels](docs/roomplan-solve.gif)

The [web app](docs/usage.md#web-app) does the same on a phone. `mise run web` starts it.

<img src="docs/roomplan-web.png" width="300" alt="The rooms of the first hotel on a phone, with the roommates of Kai">

## The problem

A class trip often stays at more than one hotel. At each hotel, the teacher wants the students to share a room with
different classmates. The hotels do not help: one has rooms for two, the next has rooms for three.

A teacher who does this by hand needs a lot of time. It is also easy to put the same two students together twice.

## License

Roomplan uses the [MIT License](LICENSE).
