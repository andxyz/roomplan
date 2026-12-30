# Release Roomplan

A version tag starts a release. GitHub Actions does all other steps.

## Make a release

1. Merge the work to `main`, and look at the [checks](https://github.com/andxyz/roomplan/actions/workflows/checks.yml).
2. Choose the version. Increase the last number for a correction, and the middle number for a new function.
3. Tag the commit and push the tag:

   ```sh
   git switch main && git pull
   git tag v0.1.0
   git push origin v0.1.0
   ```

4. Follow the run: `gh run watch`
5. Install the result: `brew update && brew upgrade roomplan`, then `roomplan version`.

The version has the form `v0.1.0`, and other tags start no release. Go accepts a version from `v2` only after a change of
the module path in `go.mod`.

## What the workflow does

`.github/workflows/release.yml` has these steps:

1. It runs all checks with `checks.yml`.
2. `mise run dist` builds the two archives, and the workflow compares the version of the programs with the tag.
3. It creates the GitHub Release with the archives and `checksums.txt`.
4. `mise run formula` fills in `packaging/homebrew/roomplan.rb`.
5. It builds the bottle with this formula, runs `brew test`, and adds the bottle to the release.
6. It pushes the formula and the `README.md` of `packaging/homebrew` to
   [`andxyz/homebrew-tap`](https://github.com/andxyz/homebrew-tap).

A change in the tap itself is lost with the next release. Change the files in `packaging/homebrew`.

## Set up the tap one time

The workflow needs the tap, and a deploy key that can write to it. The secret `HOMEBREW_TAP_DEPLOY_KEY` of
`andxyz/roomplan` holds the private part of the key.

```sh
gh repo create andxyz/homebrew-tap --public --add-readme --description "Homebrew formulae of andxyz"
ssh-keygen -t ed25519 -N "" -C "roomplan release" -f tap_deploy_key
gh repo deploy-key add tap_deploy_key.pub --repo andxyz/homebrew-tap --allow-write --title "roomplan release"
gh secret set HOMEBREW_TAP_DEPLOY_KEY --repo andxyz/roomplan < tap_deploy_key
rm tap_deploy_key tap_deploy_key.pub
```

To replace the key, delete the old one on the settings page of the tap, and run the last four commands again.

## If a run fails

A second run for the same tag replaces the files of the release and the formula.

- A cause outside the code, for example a network error: run `gh run rerun --failed`.
- A cause in the code: the tag must move to the corrected commit. If the tap does not have this version yet, delete the
  release and the tag, and start again:

  ```sh
  gh release delete v0.1.0 --cleanup-tag --yes
  git tag -d v0.1.0
  ```

Do not run an old tag again after a newer release. The tap would go back to the old version.

## If a release is bad

Release a corrected version. `brew upgrade` only goes to a higher version, so this is the only way that reaches each
person without more work.

If the correction needs time, stop new installs of the bad version. Revert the last commit in the tap:

```sh
git clone git@github.com:andxyz/homebrew-tap.git
cd homebrew-tap
git revert HEAD
git push
```

A person who already has the bad version then types `brew update && brew reinstall roomplan`. Do not delete the release
that the formula in the tap names, because Homebrew downloads the bottle from it.

## Try a change to the formula

A formula downloads its files from a release, so use the files of the last one. This example uses `0.1.0`:

```sh
gh release download v0.1.0 --dir dist --clobber
tools/formula.sh 0.1.0
brew tap andxyz/tap
cp dist/roomplan.rb "$(brew --repository andxyz/tap)/Formula/roomplan.rb"
brew reinstall --build-from-source andxyz/tap/roomplan
brew test andxyz/tap/roomplan
brew style andxyz/tap/roomplan
```

Then remove the change from the local tap: `git -C "$(brew --repository andxyz/tap)" checkout .`
