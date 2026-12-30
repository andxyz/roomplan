# Install Roomplan on a Mac

This guide is for a person who is not a programmer. You copy three commands, and then Roomplan opens in your browser.

## What you need

- A Mac with an Apple chip. Select the Apple menu, then **About This Mac**. The line **Chip** must say "Apple M1" or a
  later chip.
- macOS 15 or later. The same window shows the version of macOS.
- The password that you use to log in to the Mac.

## 1. Install Homebrew

Homebrew is a free program that installs other programs. If you already have it, go to step 2.

1. Download [Homebrew.pkg](https://github.com/Homebrew/brew/releases/latest/download/Homebrew.pkg).
2. Open the file from your Downloads folder and follow the steps. The Mac asks for your password.

## 2. Install Roomplan

1. Open the Terminal app: press Command and Space, type `Terminal`, and press Enter.
2. Copy this line, paste it into the Terminal window, and press Enter:

   ```sh
   brew install andxyz/tap/roomplan
   ```

3. Homebrew asks "Do you want to proceed with the trust change? [y/n]". It asks because Roomplan does not come from the
   Homebrew project. Press `y`.

Wait until the text "To start Roomplan in your browser, type: roomplan_web" shows.

## 3. Start Roomplan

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

## Remove Roomplan

```sh
brew uninstall roomplan
```

This keeps the saved rooms with the names of your students. To delete them too, open Finder, select **Go > Go to Folder**,
type `~/Library/Application Support`, and move the folder `roomplan` to the Trash.

## If something goes wrong

| Message or problem | Solution |
|---|---|
| `command not found: brew` | Close the Terminal window and open a new one. If the message stays, do step 1 again. |
| `command not found: roomplan_web` | Do step 2 again, and look for an error in the text. |
| `another program uses port 7666` | Type `roomplan_web --port 7777`. |
| "The Roomplan server gives no answer" in the browser | The Terminal window is closed. Do step 3 again. |
| Homebrew asks for the Command Line Tools | Your macOS is older than macOS 15. Update macOS in System Settings. |
| You want to use a phone | See [Use the app on a phone](usage.md#use-the-app-on-a-phone). |

For another problem, [open an issue](https://github.com/andxyz/roomplan/issues) and copy the text of the Terminal window
into it. Remove the names of students first.
