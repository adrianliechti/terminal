package vt

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
	"testing"
	"unicode"
	"unicode/utf8"
)

// ghosttyKey is a test of key_encode.zig.
type ghosttyKey struct {
	Name  string
	Mac   bool
	Mode  string
	Event struct {
		Key       string
		Action    string
		Text      string          `json:"utf8"`
		Mods      map[string]any  `json:"mods"`
		Consumed  map[string]bool `json:"consumed_mods"`
		Unshifted any             `json:"unshifted_codepoint"`
		Composing bool
	}
	Options struct {
		Kitty      map[string]bool `json:"kitty_flags"`
		Other2     bool            `json:"modify_other_keys_state_2"`
		Keypad     bool            `json:"keypad_key_application"`
		NumLock    *bool           `json:"ignore_keypad_with_numlock"`
		Backarrow  bool            `json:"backarrow_key_mode"`
		AltEscape  *bool           `json:"alt_esc_prefix"`
		OptionMeta any             `json:"macos_option_as_alt"`
	}
	Want string
}

var ghosttyNames = map[string]string{
	"unidentified": "", "space": " ", "shift_left": "Shift", "shift_right": "Shift", "control_left": "Control", "control_right": "Control",
	"alt_left": "Alt", "alt_right": "Alt", "numpad_enter": "Enter", "numpad_1": "1",
	"minus": "-", "bracket_left": "[", "semicolon": ";", "period": ".",
}

// These differ from Ghostty for a reason.
var ghosttyKeyDeviations = map[string]string{
	"kitty: plain text":                            "keys have one character",
	"kitty: shift+a on US keyboard":                "it does not tell that Shift went into the character, but pages always do",
	"kitty: matching unshifted codepoint":          "it does not tell that Shift went into the character, but pages always do",
	"kitty: enter with utf8 (dead key state)":      "pages tell about such text without a key",
	"kitty: backspace with utf8 (dead key state)":  "pages tell about such text without a key",
	"legacy: backspace with utf8 (dead key state)": "pages tell about such text without a key",
	"legacy: alt+unicode only unshifted":           "keys have a character",
	"legacy: fixterm awkward letters":              "as in xterm: else Ctrl+[ is no Escape and Ctrl+I no Tab for programs that do not ask",
	"legacy: ctrl+shift+letter ascii":              "as in xterm, for programs that do not ask",
	"legacy: f1":                                   "Ctrl+F3 as in xterm and its terminfo entry",
}

func TestGhosttyKeys(t *testing.T) {
	data, err := os.ReadFile("testdata/ghostty/keys.json")
	if err != nil {
		t.Fatal(err)
	}
	var tests []ghosttyKey
	if err := json.Unmarshal(data, &tests); err != nil {
		t.Fatal(err)
	}
	for i, g := range tests {
		t.Run(fmt.Sprintf("%d %s", i, g.Name), func(t *testing.T) {
			if why := ghosttyKeyDeviations[g.Name]; why != "" {
				t.Skip(why)
			}
			term := New(Options{Cols: 80, Rows: 24})
			e := KeyEvent{Action: Press}
			switch g.Event.Action {
			case "repeat":
				e.Action = Repeat
			case "release":
				e.Action = Release
			}
			for i, part := range strings.Split(g.Event.Key, "_") {
				if part != "" && (i > 0 || part != "unidentified") {
					e.Code += strings.ToUpper(part[:1]) + part[1:]
				}
			}
			name, known := ghosttyNames[g.Event.Key]
			switch {
			case utf8.RuneCountInString(g.Event.Text) >= 1 && !strings.ContainsFunc(g.Event.Text, unicode.IsControl):
				e.Key = g.Event.Text
			case known:
				e.Key = name
			case strings.HasPrefix(e.Code, "Key"):
				e.Key = strings.ToLower(e.Code[3:])
			case strings.HasPrefix(e.Code, "Digit"):
				e.Key = e.Code[5:]
			default:
				e.Key = e.Code
			}
			if c, ok := g.Event.Unshifted.(map[string]any); ok {
				e.Unshifted, _ = utf8.DecodeRuneInString(c["char"].(string))
			} else if n, ok := g.Event.Unshifted.(float64); ok {
				e.Unshifted = rune(n)
			}
			for name, on := range g.Event.Mods {
				if sides, ok := on.(map[string]any); ok {
					for side, where := range sides {
						if where == "right" {
							e.OnlyRight |= map[string]Mods{"ctrl": ModCtrl, "alt": ModAlt, "shift": ModShift, "super": ModSuper}[side]
						}
					}
					continue
				}
				if on == true {
					e.Mods |= map[string]Mods{"shift": ModShift, "ctrl": ModCtrl, "alt": ModAlt, "super": ModSuper, "caps_lock": ModCapsLock, "num_lock": ModNumLock}[name]
				}
			}
			o := g.Options
			// What pane.js does with Option.
			if g.Mac && e.Mods&ModAlt != 0 && e.text() != "" {
				if o.OptionMeta == true || o.OptionMeta == "true" {
					if e.Key = string(e.Unshifted); e.Mods&ModShift != 0 && e.Key == "." {
						e.Key = ">"
					}
				} else {
					e.AltGraph = true
				}
			}
			e.AltGraph = e.AltGraph || g.Event.Consumed["alt"]
			if g.Mode == "kitty" {
				flags := 0
				for name, on := range o.Kitty {
					if on {
						flags |= map[string]int{"disambiguate": 1, "report_events": 2, "report_alternates": 4, "report_all": 8, "report_associated": 16}[name]
					}
				}
				term.Write(fmt.Appendf(nil, "\x1b[=%du", flags))
			}
			if o.Other2 {
				term.Write([]byte("\x1b[>4;2m"))
			}
			if o.Keypad {
				term.Write([]byte("\x1b="))
			}
			if o.Backarrow {
				term.Write([]byte("\x1b[?67h"))
			}
			if o.NumLock == nil || !*o.NumLock {
				term.Write([]byte("\x1b[?1035l"))
			}
			if g.Event.Composing {
				t.Skip("the page does not send keys that compose")
			}
			// JSON has the bytes of the test as characters.
			if got := string(term.EncodeKey(e)); got != g.Want {
				t.Errorf("%+v with %+v\n got %q\nwant %q", e, o, got, g.Want)
			}
		})
	}
}

// xtermKey is what an encoder of xterm.js returned in a test that passed.
type xtermKey struct {
	Kind  string
	Name  string
	Event struct {
		Key, Code         string
		KeyCode           int
		ShiftKey, CtrlKey bool
		AltKey, MetaKey   bool
	}
	App, Mac, Meta bool
	Flags          int
	Action         Action
	Want           string
	Type           int
}

var xtermKeyDeviations = map[string]string{
	"evaluateKeyEscapeSequence / should handle mobile arrow events":                                            "there are no phones here",
	"evaluate / function keys F1-F12 / F1 → CSI P (SS3 form)":                                                  "kitty and Ghostty send CSI",
	"evaluate / function keys F1-F12 / F2 → CSI Q (SS3 form)":                                                  "kitty and Ghostty send CSI",
	"evaluate / function keys F1-F12 / F3 → CSI R (SS3 form)":                                                  "the specification has another code because CSI R is a report",
	"evaluate / function keys F1-F12 / F4 → CSI S (SS3 form)":                                                  "kitty and Ghostty send CSI",
	"evaluate / macOS Option as Alt (macOptionIsMeta) / falls through when ev.code is not Key*/Digit* (Opt+;)": "Option is Alt with every key",
	"evaluateKeyboardEvent / modifier encoding / multiple modifiers":                                           "Windows has no character for Ctrl+Alt",
	"evaluateKeyboardEvent / ctrl+letter control characters / Ctrl+Alt+C does not produce control char":        "Windows has no character for Ctrl+Alt",
	"evaluateKeyboardEvent / problem keys from spec / Ctrl+Alt+/":                                              "Windows has no character for Ctrl+Alt",
	"evaluateKeyboardEvent / problem keys from spec / Ctrl+Break":                                              "Windows calls it VK_CANCEL",
	"evaluateKeyboardEvent / meta key / MetaLeft":                                                              "the key has a scan code",
	"evaluateKeyboardEvent / meta key / MetaRight":                                                             "the key has a scan code",
}

func TestXtermKeys(t *testing.T) {
	data, err := os.ReadFile("testdata/xterm.js/keys.json")
	if err != nil {
		t.Fatal(err)
	}
	var tests []xtermKey
	if err := json.Unmarshal(data, &tests); err != nil {
		t.Fatal(err)
	}
	byCode := map[int]string{}
	for name, vk := range virtualKeys {
		byCode[vk] = name
	}
	for i, x := range tests {
		t.Run(fmt.Sprintf("%d %s %s", i, x.Kind, x.Name), func(t *testing.T) {
			if why := xtermKeyDeviations[x.Name]; why != "" {
				t.Skip(why)
			}
			if strings.Contains(x.Name, "media keys") {
				t.Skip("they are for the computer")
			}
			if x.Kind == "kitty" && x.Flags&8 == 0 && x.Event.Key != "Enter" && strings.HasPrefix(x.Event.Code, "Numpad") {
				t.Skip("the specification has codes for them only when they have no text")
			}
			if x.Type != 0 {
				t.Skip("that is not for the program")
			}
			term := New(Options{Cols: 80, Rows: 24, ConPTY: x.Kind == "win32"})
			switch x.Kind {
			case "kitty":
				term.Write(fmt.Appendf(nil, "\x1b[=%du", x.Flags))
			case "win32":
				term.Write([]byte("\x1b[?9001h"))
			}
			if x.App {
				term.Write([]byte("\x1b[?1h"))
			}
			e := KeyEvent{Key: x.Event.Key, Code: x.Event.Code, VirtualKey: x.Event.KeyCode, Action: max(x.Action, Press)}
			if x.Kind == "legacy" && (e.Key == "" || e.Key == e.Code) {
				// Old tests only have the number of the key.
				if e.Key = byCode[x.Event.KeyCode]; e.Key == "" {
					const others = ";=,-./`"
					switch vk := x.Event.KeyCode; {
					case vk >= '0' && vk <= '9' || vk >= 'A' && vk <= 'Z':
						e.Key = strings.ToLower(string(rune(vk)))
					case vk >= 186 && vk <= 192:
						e.Key = others[vk-186 : vk-185]
					case vk >= 219 && vk <= 222:
						e.Key = `[\]'`[vk-219 : vk-218]
					}
					const plain, shifted = "0123456789;=,-./`[\\]'", ")!@#$%^&*(:+<_>?~{|}\""
					if i := strings.Index(plain, e.Key); x.Event.ShiftKey && e.Key != "" && i >= 0 {
						e.Key = shifted[i : i+1]
					} else if x.Event.ShiftKey {
						e.Key = strings.ToUpper(e.Key)
					}
				}
			}
			for _, m := range []struct {
				on  bool
				mod Mods
			}{{x.Event.ShiftKey, ModShift}, {x.Event.CtrlKey, ModCtrl}, {x.Event.AltKey, ModAlt}, {x.Event.MetaKey, ModSuper}} {
				if m.on {
					e.Mods |= m.mod
				}
			}
			if x.Kind == "win32" && strings.HasSuffix(e.Code, "Right") {
				e.OnlyRight = e.Mods
			}
			if x.Mac && e.Mods&ModAlt != 0 && (e.text() != "" || e.Key == "Dead") {
				if !x.Meta && e.Code == "" {
					t.Skip("the page does not send it")
				}
				if x.Meta {
					if r := e.base(); r != 0 {
						e.Key = string(r)
					}
				} else {
					e.AltGraph = true
				}
			}
			if got := string(term.EncodeKey(e)); got != x.Want {
				t.Errorf("%+v\n got %q\nwant %q", x, got, x.Want)
			}
		})
	}
}
