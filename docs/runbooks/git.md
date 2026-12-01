# Git workflow

Repository on GitHub:
`https://github.com/christiancruvinel/crisp-black-cursors`. The checkout lives
on the Windows workstation, which can build and test the cursors.

This machine authenticates with an SSH **deploy key** on `crisp-black-cursors`
only (repository Settings → Deploy keys, read/write):
`~/.ssh/crisp-black-cursors_deploy`, used through the
`github.com-crisp-black-cursors` host alias in `~/.ssh/config`. That key is not
an account SSH key and not a personal access token, so it cannot reach other
repositories. Never put a GitHub token in a tracked file.

The alias's block sets `HostName github.com`, `User git`, the key as
`IdentityFile`, `IdentitiesOnly yes`, and `HostKeyAlias github.com`. Without
`IdentitiesOnly`, SSH may offer another repository's key first; GitHub accepts
it and then refuses this repository.

Check which repository the key opens. The reply must name
`christiancruvinel/crisp-black-cursors`:

```sh
ssh -T github.com-crisp-black-cursors
```

```sh
git clone git@github.com-crisp-black-cursors:christiancruvinel/crisp-black-cursors.git
```

## Daily loop

```sh
git fetch origin
git switch main
git pull --ff-only origin main
```

Commit on `main`, then `git push origin main`. Commits and pushes happen only
on the user's command: an AI agent leaves its work uncommitted, reports what is
ready, and waits for the user to say commit, push, or both. Approval covers
that one commit or push, not the ones after it.

`main` is the only long-lived branch. Pull requests are optional until a second
person has write access; then they use a branch and a pull request, and the
owner squash-merges. Do not force-push `main`.

## Commits

Write the subject in the imperative and the body as prose: what changed and
why. Add no `Co-Authored-By` or other attribution trailer.

```text
Draw the hands white with a black outline

What changed and why, as prose.

Tested: the checks AGENTS.md lists, and any focused evidence worth recording.
```

Do not start body lines with `#`: an editor-written commit strips them as
comments.

## Line endings

`.gitattributes` stores and checks out text with LF, overriding Git for
Windows' system-wide `core.autocrlf=true`; `.bat` and `.cmd` files keep CRLF.
Run `git diff --check` before committing.

## Releases

The built scheme is not committed. To publish one, run the checks in
`AGENTS.md` on a clean `main`, then attach what the build writes to a GitHub
release tagged with a version, such as `v1.1.0`: `dist/Crisp-Black.zip`,
`dist/Crisp-Black-for-the-web.zip` and `dist/SHA256SUMS.txt`.

Publishing a release needs the owner's GitHub sign-in: the deploy key can
push the tag but cannot create releases. The agent pushes the tag and
prepares the notes; the owner attaches the files and publishes on GitHub.
