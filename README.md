<div align="center">

# Crisp Black

**A sharp, high-resolution cursor scheme for Windows 10 and 11.**<br>
Familiar Windows shapes with smooth, Mac-like rendering, easy to see on any background.

[![Latest release](https://img.shields.io/github/v/release/christiancruvinel/crisp-black-cursors?style=flat-square&label=release&color=1f2328)](https://github.com/christiancruvinel/crisp-black-cursors/releases/latest)
[![MIT license](https://img.shields.io/github/license/christiancruvinel/crisp-black-cursors?style=flat-square&color=1f2328)](LICENSE)
[![Windows 10 and 11](https://img.shields.io/badge/Windows-10%20%7C%2011-1f2328?style=flat-square)](#install)

<br>

<img src="docs/hero.png" width="800" alt="Nine Crisp Black cursors, from the arrow to the unavailable sign, on a light band and again on a dark band">

<br>
<br>

**[Download Crisp-Black.zip](https://github.com/christiancruvinel/crisp-black-cursors/releases/latest/download/Crisp-Black.zip)**
&nbsp;·&nbsp; [Install](#install)
&nbsp;·&nbsp; [All 17 cursors](#all-17-cursors)
&nbsp;·&nbsp; [For the web](#crisp-black-for-the-web)
&nbsp;·&nbsp; [Build from source](#build-from-source)

</div>

## Highlights

- **Sharp at every scaling.** Each cursor has an exact size for every display scaling from 100 % to 300 %: 13 sizes from 32 to 256 px, or 11 for the two animated ones. At the standard pointer size, Windows doesn't have to stretch them into a blur.
- **Easy to see anywhere.** Black shapes with a white edge and a soft shadow stand out on white pages, dark themes and busy photos alike. The hands are white with a black outline, like the Windows and Mac hands.
- **Out of the way when it matters.** The text cursor and the crosshair are one pixel thin at everyday sizes, so they don't cover the letter or pixel you're aiming at.
- **Complete.** All 17 pointers in Mouse Properties are covered, including the two newest, Location Select and Person Select.
- **One double-click to install.** Allow one Windows prompt, no restart needed, and one double-click to go back.
- **Drawn in code.** Every cursor is built from shapes in Go, with no image editor and no dependencies, and checked with Windows' own cursor loader.

## Install

1. Download **[Crisp-Black.zip](https://github.com/christiancruvinel/crisp-black-cursors/releases/latest/download/Crisp-Black.zip)** from the [latest release](https://github.com/christiancruvinel/crisp-black-cursors/releases/latest).
2. Right-click the zip and choose **Extract All**.
3. Open the extracted folder and double-click **Install Crisp Black**. If Windows asks whether to run it, allow it.
4. When Windows asks whether to let Windows PowerShell make changes, choose **Yes**, or type an administrator's password if it asks for one. That copies the cursors to `C:\Windows\Cursors`, where Windows finds them again after a restart.

Your cursors change at once.

> [!TIP]
> To go back, double-click **Uninstall Crisp Black**. If Crisp Black is in use, it puts the Windows default cursors back first. Allow it when Windows asks, so it can delete the cursor files too. Every account on the PC shares those files, so if another account still uses Crisp Black, run the installer again from that account.
>
> To update, run **Install Crisp Black** from a newer zip. There's no need to uninstall first.

<details>
<summary><b>What's in the zip, and other ways to install</b></summary>
<br>

```text
Crisp-Black/
├── Install Crisp Black.cmd      double-click to install
├── Uninstall Crisp Black.cmd    double-click to remove
├── How to install.txt           every way to install, step by step
├── install.inf                  classic right-click Install
├── install.ps1, uninstall.ps1   the scripts the double-click files run
├── 15 .cur and 2 .ani files     the cursors
└── LICENSE.txt
```

- **Classic.** Right-click `install.inf` and choose **Install** (on Windows 11, under **Show more options**), then allow the admin prompt. Open Mouse Properties (Windows + R, `main.cpl`), go to **Pointers**, pick **Crisp Black** and press **OK**.
- **PowerShell.** From the extracted folder:

  ```powershell
  powershell -ExecutionPolicy Bypass -File .\install.ps1
  powershell -ExecutionPolicy Bypass -File .\uninstall.ps1
  ```

  The double-click files run these same scripts, because Windows doesn't run a `.ps1` file on a double-click by itself.

</details>

## All 17 cursors

|                                                                       | Mouse Properties      | File              | Registry value |
| :-------------------------------------------------------------------: | --------------------- | ----------------- | -------------- |
| <img src="docs/cursors/pointer.png" width="32" height="32" alt="Normal Select">     | Normal Select         | `pointer.cur`     | `Arrow`        |
| <img src="docs/cursors/help.png" width="32" height="32" alt="Help Select">        | Help Select           | `help.cur`        | `Help`         |
| <img src="docs/cursors/working.png" width="32" height="32" alt="Working in Background">     | Working in Background | `working.ani`     | `AppStarting`  |
| <img src="docs/cursors/busy.png" width="32" height="32" alt="Busy">        | Busy                  | `busy.ani`        | `Wait`         |
| <img src="docs/cursors/precision.png" width="32" height="32" alt="Precision Select">   | Precision Select      | `precision.cur`   | `Crosshair`    |
| <img src="docs/cursors/text.png" width="32" height="32" alt="Text Select">        | Text Select           | `text.cur`        | `IBeam`        |
| <img src="docs/cursors/handwriting.png" width="32" height="32" alt="Handwriting"> | Handwriting           | `handwriting.cur` | `NWPen`        |
| <img src="docs/cursors/unavailable.png" width="32" height="32" alt="Unavailable"> | Unavailable           | `unavailable.cur` | `No`           |
| <img src="docs/cursors/resize-ns.png" width="32" height="32" alt="Vertical Resize">   | Vertical Resize       | `resize-ns.cur`   | `SizeNS`       |
| <img src="docs/cursors/resize-we.png" width="32" height="32" alt="Horizontal Resize">   | Horizontal Resize     | `resize-we.cur`   | `SizeWE`       |
| <img src="docs/cursors/resize-nwse.png" width="32" height="32" alt="Diagonal Resize 1"> | Diagonal Resize 1     | `resize-nwse.cur` | `SizeNWSE`     |
| <img src="docs/cursors/resize-nesw.png" width="32" height="32" alt="Diagonal Resize 2"> | Diagonal Resize 2     | `resize-nesw.cur` | `SizeNESW`     |
| <img src="docs/cursors/move.png" width="32" height="32" alt="Move">        | Move                  | `move.cur`        | `SizeAll`      |
| <img src="docs/cursors/alternate.png" width="32" height="32" alt="Alternate Select">   | Alternate Select      | `alternate.cur`   | `UpArrow`      |
| <img src="docs/cursors/link.png" width="32" height="32" alt="Link Select">        | Link Select           | `link.cur`        | `Hand`         |
| <img src="docs/cursors/location.png" width="32" height="32" alt="Location Select">    | Location Select       | `location.cur`    | `Pin`          |
| <img src="docs/cursors/person.png" width="32" height="32" alt="Person Select">      | Person Select         | `person.cur`      | `Person`       |

<details>
<summary><b>Every cursor at 32, 48, 64 and 96 px on four backgrounds</b></summary>
<br>

<img src="docs/preview.png" alt="Every Crisp Black cursor at 32, 48, 64 and 96 px on white, black, gray and dark gray">

</details>

## Cursors no scheme can change

Some cursors belong to apps, not to Windows, and look the same with any cursor scheme:

- the open and closed hands for dragging a page, a map or a picture;
- the arrow that points up and to the right in a text margin or beside line numbers, which selects a whole line, as in Word and code editors;
- zoom, copy, paint, eyedropper and other tool cursors in image, PDF and office apps.

<details>
<summary><b>Why</b></summary>
<br>

- Windows defines only the 17 pointers above. An app that needs another kind of cursor ships its own image and shows it directly. To Windows that cursor is just a picture with no role, so a scheme has nothing to put in its place.
- Web pages can ask for about 35 kinds of cursor, such as `grab`, `zoom-in` and `copy`. Browsers use the scheme for the kinds Windows has and draw the rest from their own images.
- A new pointer in Windows would reach only apps written to use it; existing apps would keep showing their own images.

Many of these images exist only at 32 px. At 125 % scaling and above, Windows stretches them, so they look blurry or blocky next to Crisp Black, which has an exact size for each scaling.

</details>

On web pages, the optional browser extension below fixes the most common ones.

## Crisp Black for the web

Web pages ask for some cursors by name that Windows doesn't have, so Chrome and Edge show their own old 32 px images for them. This small extension shows Crisp Black's instead, in an exact size for every scaling from 100 % to 300 %:

| <img src="docs/cursors/grab.png" width="32" height="32" alt="Grab"> | <img src="docs/cursors/grabbing.png" width="32" height="32" alt="Grabbing"> | <img src="docs/cursors/zoom-in.png" width="32" height="32" alt="Zoom in"> | <img src="docs/cursors/zoom-out.png" width="32" height="32" alt="Zoom out"> |
| :-: | :-: | :-: | :-: |
| Grab | Grabbing | Zoom in | Zoom out |

It isn't in the browser stores; you install it yourself:

1. Download **[Crisp-Black-for-the-web.zip](https://github.com/christiancruvinel/crisp-black-cursors/releases/latest/download/Crisp-Black-for-the-web.zip)** and extract it somewhere it can stay, such as Documents. The browser loads it from that folder every time it starts.
2. Open `chrome://extensions` in Chrome, or `edge://extensions` in Edge, and turn on **Developer mode**.
3. Choose **Load unpacked** and pick the extracted folder.

> [!NOTE]
> The browser says the extension can read and change your data on all websites. It needs that to change cursors on every page. It only reads which cursor a page asks for under the pointer, and it sends nothing anywhere.

It follows the page as it switches cursors, such as from grab to grabbing while you drag, and it leaves a page's own cursor images alone. It can't change the browser's own pages, such as settings and the built-in PDF viewer, or the middle-click scroll circle, which the browser draws itself. Right at the edges of the window, where the browser won't show a custom cursor, and on sites whose security settings block such images, the browser's own cursor appears. To update, replace the folder's files with a newer version's and press **Reload** on the extension in the extensions page.

## Build from source

You need [Go](https://go.dev/dl/) 1.26 or later and nothing else: the project uses only Go's standard library. From the repository root:

```powershell
go run ./cmd/build -out dist
```

This writes the scheme folder to `dist/Crisp Black/` and packs it into the release zip, `dist/Crisp-Black.zip`. It writes the browser extension the same way, to `dist/Crisp Black for the web/` and `dist/Crisp-Black-for-the-web.zip`, then `dist/SHA256SUMS.txt` for both zips, and `dist/preview.png`, a sheet of the written cursor files read back. `dist/` is not committed.

| Command                                                                  | What it does                                                                                                                   |
| ------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------------------------------------ |
| `go test ./...`                                                          | Tests the drawings, the file formats, the installers and the README's pictures.                                                |
| `go run ./cmd/preview -out p.png -sizes 32,48 -zoom 4 -only Arrow,IBeam` | Renders cursors straight to a sheet, for design work. Add `-anim` to show animation frames.                                    |
| `go run ./cmd/readme -out docs`                                          | Redraws the README's pictures. Run it whenever the art changes; `go test` fails until you do.                                  |
| `go run ./cmd/inspect -sheet s.png <files>`                              | Lists what is inside any `.cur` or `.ani` file, and draws it.                                                                  |
| `go run ./cmd/wincheck -sheet w.png -sizes 32,40,48 <files>`             | Asks Windows itself to load each file at each size, and reports the hotspot and draws the result. It only reads; it changes no settings. |

<details>
<summary><b>How it works</b></summary>

### Layout

- `art/` holds the drawings. Every cursor is a set of signed distance fields in a 32-unit design space. `cursors.go` has one function per pointer, and `web.go` draws the browser extension's cursors. Edges and stroke widths snap to whole pixels at each size, so straight edges stay crisp. The white edge is an exact offset of the black shape, and the hands' black outline is an exact offset of their white shape.
- `curfmt/` reads and writes `.cur` and `.ani` files.
- `scheme/` holds the list of pointers and generates the installers and `How to install.txt`.
- `webext/` builds the browser extension: its content script, `cursors.js`, and from the art the cursor images, the manifest, the icons and its own `How to install.txt`.
- `sheet/` draws contact sheets, and `cmd/` holds the commands above.

### How Windows loads cursors

These rules were measured with `LoadImageW` on Windows 11, and the build follows them:

- Windows takes the entry nearest the size it needs and rescales it, which blurs. The scheme ships exact sizes for 100 to 300 % scaling: 32, 40, 48, 56, 64, 72, 80 and 96 px. For larger pointer sizes, the static cursors also ship 112, 128, 160, 192 and 256 px, and the animated ones 128, 192 and 256 px.
- A file must not mix bitmap and PNG entries, or Windows ignores the PNG ones. Static cursors are all bitmaps, like Windows' own files.
- An `.ani` frame fails to load when its bytes outside its largest entry reach about 64 KiB. Animation frames are PNG with a lighter size list, and the build fails if a frame goes over a 56 KiB budget.

### Working on the project

[AGENTS.md](AGENTS.md) lists the working rules and the checks to run, and [the Git runbook](docs/runbooks/git.md) covers commits and releases.

</details>

## License

[MIT](LICENSE), covering both the code and the cursors it builds.
