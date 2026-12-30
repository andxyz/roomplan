# Install Roomplan on a Mac

This guide is for a person who is not a programmer. You copy a few commands, and then Roomplan opens in your browser.
You do steps 1 to 4 one time only.

## What you need

- A Mac with an Apple chip. Select the Apple menu, then **About This Mac**. The line **Chip** must say "Apple M1" or a
  later chip.
- macOS 15 or later. The same window shows the version of macOS.
- The password that you use to log in to the Mac.

## 1. Install Homebrew

Homebrew is a free program that installs other programs. If you already have it, go to step 3.

1. Open the Terminal app: press Command and Space, type `Terminal`, and press Enter.
2. Copy this line, paste it into the Terminal window, and press Enter:

   ```sh
   /bin/bash -c "$(curl -fsSL https://raw.githubusercontent.com/Homebrew/install/HEAD/install.sh)"
   ```

3. Type the password of your Mac and press Enter. Terminal does not show the password while you type.
4. Press Enter again when Homebrew asks you to continue.

Homebrew also installs the Command Line Tools of Apple. This can take some minutes. Wait until "Installation successful!"
shows.

## 2. Tell Terminal where Homebrew is

Terminal finds a program through a list of folders with the name `PATH`. Paste these two lines and press Enter:

```sh
echo 'eval "$(/opt/homebrew/bin/brew shellenv zsh)"' >> ~/.zprofile
eval "$(/opt/homebrew/bin/brew shellenv zsh)"
```

The first line is for each new Terminal window, and the second line is for this window. They show no text. They are for
`zsh`, which the Terminal app uses if you did not change it.

To test this step, type `brew --version`. A version number must show.

## 3. Install Roomplan

1. Paste this line and press Enter:

   ```sh
   brew install andxyz/tap/roomplan
   ```

2. Homebrew asks "Do you want to proceed with the trust change? [y/n]". It asks because Roomplan does not come from the
   Homebrew project. Press `y`.

Wait until the text "To start Roomplan in your browser, type: roomplan_web" shows.

## 4. Let macOS open Roomplan

macOS can put a mark on a program from the internet and then block it, because Roomplan has no paid signature from Apple.
This line removes the mark from the two programs of Roomplan:

```sh
sudo xattr -dr com.apple.quarantine /opt/homebrew/bin/roomplan /opt/homebrew/bin/roomplan_web
```

Type the password of your Mac again. The line shows no other text if all is well.

## 5. Start Roomplan

Type this in the Terminal window and press Enter:

```sh
roomplan_web
```

Your browser opens with Roomplan. If it does not, open <http://localhost:7666>.

Keep the Terminal window open while you use Roomplan. To stop Roomplan, close that window. If the Mac asks, select
**Terminate**.

Next time, open Terminal and do only this step.

## Keep your work

- **Download plan file** saves the trip as a file. Do this before you close the browser tab.
- To continue later, select the menu with the three dots, then **Open plan file**.
- **Save these rooms** remembers who shared a room, so that the next trip gives new roommates. It does not save the trip.

Only your Mac can open Roomplan, and it sends the names of your students to no other place.

## Get a new version

Stop Roomplan first. Then type:

```sh
brew update && brew upgrade roomplan
```

Then do step 4 again, because the new version has new files.

## Remove Roomplan

```sh
brew uninstall roomplan
```

This keeps the saved rooms with the names of your students. To delete them too, open Finder, select **Go > Go to Folder**,
type `~/Library/Application Support`, and move the folder `roomplan` to the Trash.

## If something goes wrong

| Message or problem | Solution |
|---|---|
| `command not found: brew` | Do step 2 again. |
| `command not found: roomplan_web` | Do step 2 again. If the message stays, do step 3 again and look for an error in the text. |
| "Apple could not verify" or "cannot be opened" | Do step 4 again. |
| `another program uses port 7666` | Type `roomplan_web --port 7777`. |
| "The Roomplan server gives no answer" in the browser | The Terminal window is closed. Do step 5 again. |
| Homebrew asks for the Command Line Tools | Type `xcode-select --install`, follow the steps, and do step 3 again. This can occur after a large update of macOS. |
| You want to use a phone | See [Use the app on a phone](usage.md#use-the-app-on-a-phone). |

For another problem, [open an issue](https://github.com/andxyz/roomplan/issues) and copy the text of the Terminal window
into it. Remove the names of students first.
