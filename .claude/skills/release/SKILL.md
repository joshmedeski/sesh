---
name: release
description: Cut a sesh release. Drafts the version and release notes from everything merged since the last tag, waits for approval, then pushes an annotated tag and publishes the notes. Use when the user asks to release, tag a version, or write release notes.
metadata:
  internal: true
---

# Release

A tag push publishes immediately: `.github/workflows/release.yml` runs on any tag, GoReleaser creates the GitHub release with binaries and packages, and the `rpm-repo` job updates the signed RPM repository. There is no draft stage, so the tag waits for the user's go-ahead (step 4).

## 1. Gather

Release from an up-to-date `main`:

```sh
git pull --tags
PREV=$(git describe --tags --abbrev=0)
git log "$PREV"..HEAD --pretty='%h %s (%an)'
gh release view "$PREV"
gh run list --branch main --limit 1
```

The commit log is what ships. Read each commit's PR (`gh pr view <n>`) for what changed from the user's side. A PR merged into a feature branch ships inside that branch's squash commit, so it shares that commit's bullet.

Done when every commit since `$PREV` has a place in the draft or a reason to be left out, CI on `HEAD` has passed, and you have checked the previous notes for anything held back (a pinned dependency, a deferred change) that this range undoes.

## 2. Pick the version

- **Patch** (`v2.30.1`): the range only fixes things.
- **Minor** (`v2.36.0`): the range adds anything.
- **Major**: when a change alters existing behaviour (a renamed source, different session names, a removed flag), name it and ask whether it warrants v3. The user has weighed a v3 bump before.

## 3. Draft the notes

Write them to `/tmp/sesh-<version>-notes.md` in the format below.

## 4. Stop for approval

Show the version, the notes, and anything that looks off: a held-back dependency now bumped, CI still running or red, a behaviour change. End the turn there. Tag only once the user approves this version and these notes.

## 5. Tag and publish

```sh
git tag -a vX.Y.Z -m vX.Y.Z
git push origin vX.Y.Z
gh run watch "$(gh run list --workflow release.yml --limit 1 --json databaseId -q '.[0].databaseId')" --exit-status
gh release edit vX.Y.Z --notes-file /tmp/sesh-vX.Y.Z-notes.md
open https://github.com/joshmedeski/sesh/releases/tag/vX.Y.Z
```

Run the watch in the background. If the run fails, report the failing job with its log and wait: deleting or moving a published tag is the user's call.

Done when the run passed, the release shows the approved notes, and its assets are attached.

## Notes format

The last release (`gh release view "$PREV"`) is the style reference. The shape:

```markdown
## ✨ Features

- **Short title**: What users can now do, in one or two plain sentences, with the flag or config key in backticks. (#123)

## 🐛 Fixes

- **Short title**: What was broken from the user's side, and what happens now. (#124, thanks @contributor)

## 🔧 Behind the Scenes

- Bumped lipgloss, x/ansi and x/term. (#125)

## 👋 New Contributors

- @contributor made their first contribution in #124

**Full Changelog**: https://github.com/joshmedeski/sesh/compare/vPREV...vX.Y.Z
```

- Include only sections that have bullets. Order bullets by how much users will notice them.
- Title each bullet with the feature or the symptom, in the user's words rather than the commit subject.
- Reference PRs as `(#123)`, several as `(#550, #551)`. A commit pushed straight to `main` gets no reference.
- Thank every author other than @joshmedeski and bots inside the bullet: `(#124, thanks @login)`.
- Behind the Scenes holds CI, docs, refactors and dependency bumps as plain bullets with no bold title. Name the bumped packages and any version deliberately held back.
- A behaviour change says how existing setups are affected: the old name still works, a deprecation notice appears, a config needs editing.
- A new contributor is someone whose merged PRs (`gh pr list --state merged --author <login> --json number`) all fall in this release.
- The release title stays the tag. For a big release, offer a short intro paragraph above the sections; banner images are the user's to add.
