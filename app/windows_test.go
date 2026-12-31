package app

import (
	"bufio"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/adrianliechti/terminal/config"
)

// twoWindows returns an application whose second window is "w1", as if it had
// been opened.
func twoWindows(t *testing.T) *App {
	t.Helper()
	profiles := []config.Profile{{ID: "sh", Name: "Shell", Command: "sleep 60"}}
	a := New(Options{Store: config.Open(filepath.Join(t.TempDir(), "settings.json"), profiles)})
	t.Cleanup(a.Close)
	a.windows["w1"] = &window{id: "w1", events: map[chan []byte]bool{}}
	return a
}

func request(t *testing.T, a *App, method, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	w := httptest.NewRecorder()
	a.ServeHTTP(w, httptest.NewRequest(method, path, strings.NewReader(body)))
	return w
}

func TestTabsMoveBetweenWindows(t *testing.T) {
	a := twoWindows(t)
	server := httptest.NewServer(a)
	t.Cleanup(server.CloseClientConnections)

	if w := request(t, a, "POST", "/api/message?window=w1", `{"type":"take"}`); w.Code != http.StatusConflict {
		t.Fatalf("a message to a page that does not listen got %d", w.Code)
	}
	response, err := http.Get(server.URL + "/api/events?window=w1")
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	lines := bufio.NewScanner(response.Body)
	lines.Scan() // the page listens now

	if w := request(t, a, "POST", "/api/message?window=w1", `{"type":"take","at":2}`); w.Code != http.StatusNoContent {
		t.Fatalf("the message got %d: %s", w.Code, w.Body)
	}
	for lines.Scan() && !strings.HasPrefix(lines.Text(), "data: ") {
	}
	if got := lines.Text(); got != `data: {"type":"take","at":2}` {
		t.Fatalf("the page got %q", got)
	}
}

func TestProgramsOutliveTheWindowTheyLeft(t *testing.T) {
	a := twoWindows(t)
	s, err := a.newPane(paneRequest{Profile: "sh"})
	if err != nil {
		t.Skip(err) // no such program here
	}
	layout := `{"active":0,"tabs":[{"focus":"` + s.id + `","root":{"pane":"` + s.id + `"}}]}`
	request(t, a, "PUT", "/api/layout?window=", layout)
	request(t, a, "PUT", "/api/layout?window=", `{"active":0,"tabs":[]}`)
	request(t, a, "PUT", "/api/layout?window=w1", layout)
	a.WindowClosed("")
	if a.pane(s.id) == nil {
		t.Fatal("the program ended with the window that it had left")
	}
	a.WindowClosed("w1")
	if a.pane(s.id) != nil {
		t.Fatal("the program goes on without a window")
	}
}

func TestWindowsHaveTheTitleOfTheTabInFront(t *testing.T) {
	a := twoWindows(t)
	a.windows["w1"].events[make(chan []byte)] = true
	a.windows["w10"] = &window{id: "w10", events: map[chan []byte]bool{make(chan []byte): true}}
	a.windows["w2"] = &window{id: "w2", events: map[chan []byte]bool{}} // its page did not load yet
	request(t, a, "PUT", "/api/layout?window=w1", `{"active":1,"tabs":[{"title":"one"},{"title":"two"}]}`)

	var list []struct{ ID, Title string }
	if err := json.Unmarshal(request(t, a, "GET", "/api/windows?window=", "").Body.Bytes(), &list); err != nil {
		t.Fatal(err)
	}
	if len(list) != 2 || list[0].ID != "w1" || list[0].Title != "two" || list[1].ID != "w10" || list[1].Title != Name {
		t.Fatalf("got %+v", list)
	}
}
