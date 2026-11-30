# Crisp Black cursors

A Windows 10/11 cursor scheme with Windows shapes and Mac-style rendering. Most
cursors are a black shape with a white edge and a soft shadow. The hands (Link,
Location and Person Select) are white with a black outline, as on Windows and
the Mac. Either way, every cursor stays visible on white, black, gray and
dark-theme surfaces. All 17 roles in Mouse Properties are covered, at 13 sizes
from 32 to 256 px.

![Every cursor at 32, 48, 64 and 96 px on white, black, gray and dark gray](docs/preview.png)

## Install

1. Download `Crisp-Black.zip` from the latest release.
2. Right-click it and choose Extract All.
3. In the extracted folder, double-click **Install Crisp Black**. If Windows
   asks whether to run it, allow it.

It needs no admin rights, and the cursors change at once. To go back,
double-click **Uninstall Crisp Black**: if the scheme is in use, it first puts
back the Windows default cursors. `How to install.txt` in the folder says the
same.

Other ways, from the same folder:

- **Classic.** Right-click `install.inf` and choose Install; on Windows 11
  that is under "Show more options". Allow the admin prompt. Then open Mouse
  Properties (Windows+R, `main.cpl`), go to Pointers, pick "Crisp Black" and
  press OK.
- **PowerShell.** The double-click files run these scripts, which Windows does
  not run on a double-click by itself:

  ```powershell
  powershell -ExecutionPolicy Bypass -File .\install.ps1
  powershell -ExecutionPolicy Bypass -File .\uninstall.ps1
  ```

## Roles

| Mouse Properties      | Registry      | File              |
| --------------------- | ------------- | ----------------- |
| Normal Select         | `Arrow`       | `pointer.cur`     |
| Help Select           | `Help`        | `help.cur`        |
| Working in Background | `AppStarting` | `working.ani`     |
| Busy                  | `Wait`        | `busy.ani`        |
| Precision Select      | `Crosshair`   | `precision.cur`   |
| Text Select           | `IBeam`       | `text.cur`        |
| Handwriting           | `NWPen`       | `handwriting.cur` |
| Unavailable           | `No`          | `unavailable.cur` |
| Vertical Resize       | `SizeNS`      | `resize-ns.cur`   |
| Horizontal Resize     | `SizeWE`      | `resize-we.cur`   |
| Diagonal Resize 1     | `SizeNWSE`    | `resize-nwse.cur` |
| Diagonal Resize 2     | `SizeNESW`    | `resize-nesw.cur` |
| Move                  | `SizeAll`     | `move.cur`        |
| Alternate Select      | `UpArrow`     | `alternate.cur`   |
| Link Select           | `Hand`        | `link.cur`        |
| Location Select       | `Pin`         | `location.cur`    |
| Person Select         | `Person`      | `person.cur`      |

## Cursors no scheme can change

A Windows cursor scheme replaces the 17 roles above and nothing else. Apps
also show cursors of their own, and those look the same with this scheme,
any other scheme, or none:

- the open and closed hands for dragging a page, a map or a picture;
- the arrow pointing up and to the right in a text margin or beside line
  numbers, which selects a whole line, as in Word and code editors;
- zoom, copy, paint, eyedropper and other tool cursors in image, PDF and
  office apps.

Why:

- Windows defines only these 17 roles. An app that needs another kind of
  cursor ships its own image and shows it directly. To Windows that cursor
  is just a picture with no role, so there is nothing to put in its place.
- Web pages can ask for about 35 kinds of cursor, such as `grab`, `zoom-in`
  and `copy`. Browsers use the scheme for the kinds Windows has and draw the
  rest from their own images.
- A new role in Windows would only reach apps written to use it; existing
  apps would keep showing their own images.

Many of these images exist only at 32 px. At 125 % scaling and above,
Windows stretches them, so they look blurry or blocky next to the scheme's
cursors, which come in an exact size for each scaling.

## Build

Requires Go only, with the standard library and no other modules.

```powershell
go run ./cmd/build -out dist
```

Run it from the repository root. It writes the scheme folder to
`dist/Crisp Black/`: the cursors, the installers, `How to install.txt` and the
license as `LICENSE.txt`. It packs those files into the release zip,
`dist/Crisp-Black.zip`, at its top level, since Extract All makes the folder.
It also writes a sheet of the written files, read back, to `dist/preview.png`.
`dist/` is not committed.

Other tools:

- `go run ./cmd/preview -out p.png -sizes 32,48 -zoom 4 -only Arrow,IBeam`
  renders the art straight to a sheet. Add `-anim` to show animation frames.
  With no size flags it draws the README's sheet:
  `go run ./cmd/preview -out docs/preview.png`.
- `go run ./cmd/inspect -sheet s.png <files>` lists what is inside any
  `.cur` or `.ani` file and draws it.
- `go run ./cmd/wincheck -sheet w.png -sizes 32,40,48 <files>` asks Windows
  itself to load each file at each size. It reports the hotspot and draws the
  cursor as Windows renders it. It only loads files into memory and changes
  no settings.
- `go test ./...` runs the file format and scheme tests.

## Layout

- `art/` holds the drawings. Every cursor is a set of signed distance fields
  in a 32-unit design space. `cursors.go` has one function per role. Edges
  and stroke widths snap to whole pixels at each size, so straight edges stay
  crisp. The white edge is an exact offset of the black shape, and the hand's
  black outline is an exact offset of its white shape.
- `curfmt/` reads and writes `.cur` and `.ani`.
- `scheme/` holds the role list and generates `install.inf` and the scripts.
- `sheet/` draws contact sheets.

## How Windows loads cursors

These rules were measured with `LoadImageW` on Windows 11, and the build
follows them:

- Windows takes the entry nearest the size it needs and rescales it, which
  blurs. The scheme ships exact sizes for 100 to 250 % scaling:
  32, 40, 48, 56, 64, 72, 80 and 96 px. It also ships 112, 128, 160, 192
  and 256 px for larger pointer sizes.
- A file must not mix bitmap and PNG entries, or Windows ignores the PNG
  ones. Static cursors are all bitmaps, like Windows' own files.
- An `.ani` frame fails to load when its bytes outside its largest entry
  reach about 64 KiB. Animation frames are PNG with a lighter size list.
  The build fails if a frame goes over a 56 KiB budget.

## License

MIT, in [LICENSE](LICENSE). It covers the code and the cursors it builds.
