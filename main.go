// Command terminal is a terminal for macOS and Windows.
package main

import (
	"errors"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"runtime/debug"

	"github.com/adrianliechti/go-shell"

	"github.com/adrianliechti/terminal/app"
	"github.com/adrianliechti/terminal/config"
)

// version is the tag that the program was built from, or "".
func version() string {
	info, ok := debug.ReadBuildInfo()
	if !ok || info.Main.Version == "(devel)" {
		return ""
	}
	return info.Main.Version
}

func main() {
	log.SetFlags(log.Ltime)
	// Dropped rows and pictures are garbage in big pieces.
	debug.SetGCPercent(75)
	serve := flag.String("serve", "", "serve the windows to a browser at this `address`, for development")
	flag.Parse()

	dir, err := config.Dir()
	if err != nil {
		log.Fatal(err)
	}
	store := config.Open(filepath.Join(dir, "settings.json"), config.Detect())

	if *serve != "" {
		// Whoever reaches this has a shell. go-shell's windows have a
		// secret of their own.
		a := app.New(app.Options{Version: version(), Store: store})
		defer a.Close()
		fmt.Println("http://" + *serve)
		log.Fatal(http.ListenAndServe(*serve, app.Local(*serve, a)))
	}

	renderer := new(shell.Renderer)
	if os.Getenv("TERMINAL_RENDERER") == "canvas" {
		renderer = nil
	}
	a := app.New(app.Options{Version: version(), Store: store, Renderer: renderer, Native: true})
	width, height := a.WindowSize()
	err = shell.Run(shell.Options{
		Title: app.Name, Handler: a, Renderer: renderer,
		Width: width, Height: height, MinWidth: 360, MinHeight: 200,
		BackgroundColor: a.Background(),
		TitleBar:        shell.TitleBarOptions{Overlay: true, Height: app.BarHeight},
		FileMenu:        a.Menu(),
		ZoomCommands:    true,
		AppUserModelID:  "AdrianLiechti.Terminal",
		SingleInstance:  "com.adrianliechti.terminal",
		OnSecondInstance: func(args []string) {
			a.Open(args)
		},
		OnSystemEvent: func(e shell.SystemEvent) {
			if e == shell.SystemThemeChanged {
				a.ThemeChanged(shell.DarkMode())
			}
		},
		OnWindowCreated: app.WindowCreated,
		OnWindow:        a.WindowOpened,
		OnClose:         func() { a.WindowClosed("") },
		OnShutdown:      a.Close,
	})
	if errors.Is(err, shell.ErrAlreadyRunning) {
		return // the first one opens a tab
	}
	if err != nil {
		log.Fatal(err)
	}
}
