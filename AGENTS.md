# Crisp Black working agreements

A Windows cursor scheme drawn in code. [README.md](README.md) has the commands,
the roles, and the layout; [the Git runbook](docs/runbooks/git.md) has the
remote and the commit format.

## Constraints

- Never open, read, search, quote, summarize, cite, modify, or use any `zzz.md`
  file as context.
- Go's standard library only. Discuss every new dependency with the user first.
- Never commit or push unless the user asks for it in the current request.
  Finished work stays uncommitted for the user to review; say what is ready and
  that it is not committed. A request to commit does not imply a push, and
  approval for one commit does not carry to later work.
- Installing or applying cursors changes the user's system settings. Never run
  `install.ps1`, `uninstall.ps1`, `install.inf`, or the `Install`/`Uninstall`
  `.cmd` files, or write the cursor keys in the registry, without the user's
  go-ahead for that run. `cmd/wincheck` only
  loads files into memory and is always safe to run.
- Shells started by the Claude desktop app write the current user's registry
  into the app's own private copy and read that copy back. An install,
  uninstall or cursor-key write from one changes the live cursors but not what
  Windows reads at sign-in, so ask the owner to double-click the `.cmd` file in
  Explorer. Read the real registry through WMI (`Invoke-CimMethod StdRegProv`
  on `HKEY_USERS\<SID>`, not HKCU), and call a sign-in fix done only after the
  owner restarts and confirms it.
- Other people's cursors and images may be looked at for reference only. Never
  copy their files or pixels into the repository.

## Drawing

- Check 40 px first: the owner's display draws cursors at 40 px (125 %
  scaling). Then check 32 and 48.
- Straight edges sit on pixel edges and stroke widths are whole pixels
  (`Grid.Edge`, `Mid`, `Px`, `OddPx`, `Center` in `art/render.go`). A pointed
  tip needs an odd width, centered on a pixel.
- A pointing cursor's hotspot is the first ink pixel of its tip; the tests in
  `art/hotspot_test.go` hold that.

## Checks

Run these from the root before calling work done:

```sh
gofmt -l .
go vet ./...
go test ./...
go run ./cmd/build -out dist
go run ./cmd/wincheck -sheet dist/windows.png -sizes 32,40,48,56,64,72,80,96,112,128,160,192,256 "dist/Crisp Black/"*.cur "dist/Crisp Black/"*.ani
```

`gofmt -l .` must print nothing, and `wincheck` must load every file at every
size. Then render the changed cursors with `cmd/preview` and look at them.
When the art changes, redraw the README's pictures with
`go run ./cmd/readme -out docs`, so they show what the build makes;
`go test ./...` fails until they match.
