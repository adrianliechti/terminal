# Terminal

A terminal for macOS and Windows with tabs, split panes and profiles. It is
written in Go: the terminal itself, the text and the pictures are drawn by the
program and shown on native surfaces. Only the bar with the tabs, the menus and
the settings are a web page.

- **Compatible**: xterm sequences, 24-bit color, all underlines, hyperlinks,
  synchronized output, the kitty keyboard and the mouse protocols. The tests of
  Ghostty and xterm.js run against it.
- **Pictures**: the kitty graphics protocol, with animations and Unicode
  placeholders, sixel and iTerm2 images. On Windows too, since it brings
  Microsoft's current pseudo console (ConPTY) along.
- **Fonts**: Cascadia Mono comes along with the Powerline and Nerd Font icons.
  Boxes, blocks, braille and Powerline shapes are drawn, so they always fit.
  Other fonts can have ligatures.
- **Profiles** as in Windows Terminal: shells, WSL distributions and SSH hosts
  are found, and every profile inherits what it does not set.
- **Tabs** move between windows while their programs keep running. Drag a tab
  out to make a new window or into another window's tab bar. In macOS full screen,
  move the pointer to the top edge to show the tabs beside the window controls.
  The terminal keeps its full height.
- **Panes** split to the right and down, by the menu, by keys, and with the
  mouse on the line between them.
- **Shell integration** for zsh, bash, fish and PowerShell without any setup:
  new tabs start in the same directory, and you can jump between commands,
  select the output of one, and hear when a long one ended.
- Search, selection of words, lines and blocks, titles, progress and bells in
  tabs, a command palette, light and dark color schemes.

## Install

`task install` builds the application and puts it into `/Applications` or
`%LOCALAPPDATA%\Programs\Terminal`. It needs [Go](https://go.dev) and
[Task](https://taskfile.dev), and Xcode's command line tools on macOS.
macOS 26 and Windows 10 are the oldest systems.

`task dev` serves the windows to a browser at <http://127.0.0.1:7777>, on any
system. The page draws the terminal itself then.

## Settings

The settings page writes `settings.json` in `~/Library/Application
Support/Terminal` or `%APPDATA%\Terminal`. Changes in the file show right away.
It only has what differs from the defaults:

```json
{
  "copyOnSelect": true,
  "keybindings": { "splitRight": ["ctrl+shift+e"] },
  "profiles": {
    "defaults": { "font": { "size": 13 }, "colorScheme": "Tokyo Night" },
    "list": [
      { "id": "logs", "name": "Logs", "command": "journalctl -f", "tabColor": "#46a758" }
    ]
  }
}
```

## Packages

| Package  | What it is for |
| -------- | -------------- |
| `vt`     | The terminal: parser, screen, history, input. No dependencies on the others |
| `render` | Draws a terminal into layers of images |
| `pty`    | Runs programs in pseudo terminals and pseudo consoles |
| `pane`   | All three in an element of a page. Other applications can use it |
| `config` | Settings, profiles and color schemes |
| `app`    | The windows |

`go run ./tools/shot -o picture.png -- htop` draws a program without a window.

## Panes in other applications

A page connects an element with `pane.js`, which `pane.Assets()` has. The other
end is a `pane.New(pane.Options{...})`, whose `ServeHTTP` is the WebSocket. It
starts a program itself or, with `Remote`, shows one that the page has: the page
writes the output with `pane.write(text)` and gets `input` events. Panes draw on
a canvas, or with `pane/native` on a surface of a
[go-shell](https://github.com/adrianliechti/go-shell) window. `pane` itself
needs neither go-shell nor cgo.

## Tests

`task test` runs the regular tests, among them the files of xterm.js, adopted
tests of Ghostty, and random sessions that the original xterm recorded.
`go test -bench . ./vt ./render` measures the speed.

On a macOS desktop, `go test -count=1 -tags terminal_live ./app/livetest`
opens a window with temporary settings to check the tabs, window controls
and pane size as it enters and leaves full screen.

[esctest](https://github.com/ThomasDickey/esctest2), which is under the GPL and
therefore not part of this repository, runs with
`go run ./tools/headless -- python3 esctest.py --expected-terminal=xterm`.

## Release

On the release Mac, run `task setup:signing` once. The private key stays in
Keychain. Commit the public fingerprint in `scripts/macos-release-identity`
before tagging a release.

From a clean checkout of the tag, `task release:app -- --skip=publish` builds
both ZIPs locally with [GoReleaser](https://goreleaser.com). The macOS app
uses the self-signed Terminal certificate. The Windows app is unsigned.

To publish the GitHub release and update Homebrew and Scoop, set
`GITHUB_TOKEN` and run `task release:app`.

## License

[MIT](LICENSE). [NOTICE](NOTICE) has the licenses of what comes along or was
adopted: Cascadia Mono, the pseudo console, and tests and tables of Ghostty and
xterm.js.
