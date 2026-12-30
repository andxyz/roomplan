# Homebrew tap of andxyz

## Roomplan

[Roomplan](https://github.com/andxyz/roomplan) decides which students share a hotel room on a school trip. Install it on a
Mac with Apple silicon and macOS 15 or later:

```sh
brew install andxyz/tap/roomplan
```

Start it in your browser:

```sh
roomplan_web
```

This also installs `roomplan`, the program for the command line.

Get a new version:

```sh
brew update && brew upgrade roomplan
```

If you do not have Homebrew yet, or if macOS blocks Roomplan, follow the
[step-by-step guide](https://github.com/andxyz/roomplan/blob/main/README.md#install).

The release workflow of `andxyz/roomplan` writes this file and the formula. Send a change to
[`packaging/homebrew`](https://github.com/andxyz/roomplan/tree/main/packaging/homebrew) in that repository.
