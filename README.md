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

`task test` runs all, among them the files of xterm.js, adopted tests of Ghostty,
and random sessions that the original xterm recorded.
`go test -bench . ./vt ./render` measures the speed.

[esctest](https://github.com/ThomasDickey/esctest2), which is under the GPL and
therefore not part of this repository, runs with
`go run ./tools/headless -- python3 esctest.py --expected-terminal=xterm`.

## Release

`task release:app` builds, signs and publishes both applications for the
current tag, with [GoReleaser](https://goreleaser.com) on a Mac. Run
`task setup:signing` once before and commit the file it writes.

## License

[MIT](LICENSE). [NOTICE](NOTICE) has the licenses of what comes along or was
adopted: Cascadia Mono, the pseudo console, and tests and tables of Ghostty and
xterm.js.
