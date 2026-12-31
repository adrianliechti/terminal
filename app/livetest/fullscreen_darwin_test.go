//go:build darwin && terminal_live

package livetest

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/adrianliechti/go-shell"

	"github.com/adrianliechti/terminal/app"
	"github.com/adrianliechti/terminal/config"
)

// AppKit runs on the main thread. The tests run on the window callback's
// goroutine with their own settings, terminal and window.
func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "terminal-live")
	if err != nil {
		panic(err)
	}
	defer os.RemoveAll(dir)
	store := config.Open(filepath.Join(dir, "settings.json"), []config.Profile{{ID: "test", Name: "Test", Command: "/bin/cat"}})
	if err := store.Save([]byte(`{"theme":"light","shellIntegration":false}`)); err != nil {
		panic(err)
	}
	renderer := new(shell.Renderer)
	a := app.New(app.Options{Store: store, Renderer: renderer, Native: true})
	defer a.Close()
	done := make(chan struct{})
	err = shell.Run(shell.Options{
		Title: "Terminal full screen test", Width: 800, Height: 500,
		Handler: a, Renderer: renderer, BackgroundColor: a.Background(),
		TitleBar: shell.TitleBarOptions{Overlay: true, Height: app.BarHeight},
		OnWindowCreated: func(handle uintptr) {
			app.WindowCreated(handle)
			watch(handle)
		},
		OnWindow: func(w *shell.Window) {
			a.WindowOpened(w)
			m.Run()
			close(done)
			if err := w.Close(); err != nil {
				panic(err)
			}
		},
	})
	if err != nil {
		panic(err)
	}
	select {
	case <-done:
	default:
		panic("window closed before the tests finished")
	}
}

func waitFor(t *testing.T, what string, check func() bool) {
	t.Helper()
	for until := time.Now().Add(8 * time.Second); time.Now().Before(until); {
		if check() {
			return
		}
		time.Sleep(50 * time.Millisecond)
	}
	t.Fatal("timed out waiting for " + what)
}

func TestFullScreen(t *testing.T) {
	const windowed = `document.querySelector('.pane')?.getBoundingClientRect().top === document.querySelector('#bar')?.offsetHeight`
	const full = `!document.querySelector('#bar') && document.querySelector('.pane')?.offsetHeight === innerHeight`
	waitFor(t, "the first tab", func() bool { return evaluate(false, windowed+" && !!document.querySelector('.tab')") })
	if !toggle() {
		t.Fatal("could not enter full screen")
	}
	waitFor(t, "the toolbar to retract and the pane to receive keyboard focus", func() bool {
		return toolbar(true, false) && evaluate(false, full+" && document.hasFocus()") &&
			evaluate(true, "document.querySelector('.tab.active')?.offsetHeight > 0")
	})
	if !evaluate(false, `window.dispatchEvent(new CustomEvent('shell:command', {detail:'renameTab'}))`) {
		t.Fatal("could not start renaming the tab")
	}
	waitFor(t, "the editor beside the traffic lights", func() bool {
		return toolbar(true, true) && evaluate(false, full) && evaluate(true, "document.activeElement.isContentEditable")
	})
	if !evaluate(true, `(() => {
		document.activeElement.textContent = 'Renamed'
		document.activeElement.dispatchEvent(new KeyboardEvent('keydown', {key:'Enter'}))
		return true
	})()`) {
		t.Fatal("could not rename the tab")
	}
	waitFor(t, "keyboard focus in the pane", func() bool { return evaluate(false, "document.hasFocus()") })
	if !evaluate(false, `(fetch('api/settings', {method:'PUT', body:'{"theme":"dark","shellIntegration":false}'}), true)`) {
		t.Fatal("could not change the theme")
	}
	waitFor(t, "dark controls and tabs", func() bool {
		return toolbar(false, false) && evaluate(true, "document.documentElement.dataset.theme === 'dark'")
	})
	if !toggle() {
		t.Fatal("could not exit full screen")
	}
	waitFor(t, "the renamed tab back in the window", func() bool {
		return evaluate(false, windowed+" && document.querySelector('.tab.active')?.title === 'Renamed'")
	})
}
