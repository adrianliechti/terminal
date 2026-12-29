package config

import (
	"runtime"
	"strconv"
)

// Action is something that keys, menus and the command palette do.
type Action struct {
	ID    string   `json:"id"`
	Name  string   `json:"name"`
	Group string   `json:"group"`
	Keys  []string `json:"keys"` // by default
}

// Actions returns all actions. Keys are written like ctrl+shift+t, with the
// names of KeyboardEvent.key in lower case, or of the character without
// modifiers.
func Actions() []Action {
	list := actions(runtime.GOOS == "darwin")
	if runtime.GOOS == "windows" {
		// As in Windows Terminal: not all programs there paste by themselves.
		for i := range list {
			if list[i].ID == "paste" {
				list[i].Keys = append([]string{"ctrl+v"}, list[i].Keys...)
			}
		}
	}
	return list
}

func actions(mac bool) []Action {
	var list []Action
	group := ""
	add := func(id, name string, macKeys, otherKeys []string) {
		keys := otherKeys
		if mac {
			keys = macKeys
		}
		list = append(list, Action{ID: id, Name: name, Group: group, Keys: keys})
	}
	k := func(keys ...string) []string { return keys }

	group = "Tabs and windows"
	add("newTab", "New Tab", k("cmd+t"), k("ctrl+shift+t"))
	add("newWindow", "New Window", k("cmd+n"), k("ctrl+shift+n"))
	add("duplicateTab", "Duplicate Tab", k("cmd+shift+t"), k("ctrl+shift+d"))
	add("renameTab", "Rename Tab", nil, nil)
	add("closePane", "Close Pane", k("cmd+w"), k("ctrl+shift+w"))
	add("closeTab", "Close Tab", k("cmd+alt+w"), nil)
	add("closeOtherTabs", "Close Other Tabs", nil, nil)
	add("closeWindow", "Close Window", k("cmd+shift+w"), k("alt+f4"))
	add("nextTab", "Next Tab", k("ctrl+tab", "cmd+shift+]"), k("ctrl+tab"))
	add("previousTab", "Previous Tab", k("ctrl+shift+tab", "cmd+shift+["), k("ctrl+shift+tab"))
	add("moveTabLeft", "Move Tab Left", nil, nil)
	add("moveTabRight", "Move Tab Right", nil, nil)
	for i := 1; i <= 8; i++ {
		n := strconv.Itoa(i)
		add("tab"+n, "Go to Tab "+n, k("cmd+"+n), k("ctrl+alt+"+n))
	}
	add("lastTab", "Go to Last Tab", k("cmd+9"), k("ctrl+alt+9"))
	for i := 1; i <= 9; i++ {
		n := strconv.Itoa(i)
		add("newTabProfile"+n, "New Tab with Profile "+n, nil, k("ctrl+shift+"+n))
	}
	add("profileMenu", "Open Profile Menu", k("cmd+shift+space"), k("ctrl+shift+space"))

	group = "Panes"
	add("splitRight", "Split Right", k("cmd+d"), k("alt+shift++"))
	add("splitDown", "Split Down", k("cmd+shift+d"), k("alt+shift+-"))
	for _, d := range [...]string{"Left", "Right", "Up", "Down"} {
		key := "arrow" + string(d[0]|0x20) + d[1:]
		add("focus"+d, "Focus Pane "+d, k("cmd+alt+"+key), k("alt+"+key))
	}
	for _, d := range [...]string{"Left", "Right", "Up", "Down"} {
		key := "arrow" + string(d[0]|0x20) + d[1:]
		add("resize"+d, "Resize Pane "+d, k("ctrl+cmd+"+key), k("alt+shift+"+key))
	}
	add("nextPane", "Next Pane", k("cmd+]"), nil)
	add("previousPane", "Previous Pane", k("cmd+["), nil)
	add("zoomPane", "Zoom Pane", k("cmd+shift+enter"), nil)
	add("equalizePanes", "Equalize Panes", k("ctrl+cmd+="), nil)

	group = "Edit"
	add("copy", "Copy", k("cmd+c"), k("ctrl+shift+c", "ctrl+insert"))
	add("paste", "Paste", k("cmd+v"), k("ctrl+shift+v", "shift+insert"))
	add("selectAll", "Select All", k("cmd+a"), k("ctrl+shift+a"))
	add("selectOutput", "Select Output of Last Command", nil, nil)
	add("find", "Find", k("cmd+f"), k("ctrl+shift+f"))
	add("findNext", "Find Next", k("cmd+g"), k("f3"))
	add("findPrevious", "Find Previous", k("cmd+shift+g"), k("shift+f3"))
	add("clear", "Clear", k("cmd+k"), k("ctrl+shift+k"))
	add("reset", "Reset Terminal", nil, nil)

	group = "Scroll"
	add("scrollUp", "Scroll Up", nil, k("ctrl+shift+arrowup"))
	add("scrollDown", "Scroll Down", nil, k("ctrl+shift+arrowdown"))
	add("scrollPageUp", "Scroll Page Up", k("cmd+pageup", "shift+pageup"), k("ctrl+shift+pageup"))
	add("scrollPageDown", "Scroll Page Down", k("cmd+pagedown", "shift+pagedown"), k("ctrl+shift+pagedown"))
	add("scrollTop", "Scroll to Top", k("cmd+home"), k("ctrl+shift+home"))
	add("scrollBottom", "Scroll to Bottom", k("cmd+end"), k("ctrl+shift+end"))
	add("previousPrompt", "Go to Previous Command", k("cmd+arrowup"), nil)
	add("nextPrompt", "Go to Next Command", k("cmd+arrowdown"), nil)

	group = "View"
	add("palette", "Command Palette", k("cmd+shift+p"), k("ctrl+shift+p"))
	add("settings", "Settings", k("cmd+,"), k("ctrl+,"))
	add("increaseFont", "Increase Font Size", k("cmd+=", "cmd++"), k("ctrl+=", "ctrl++"))
	add("decreaseFont", "Decrease Font Size", k("cmd+-"), k("ctrl+-"))
	add("resetFont", "Reset Font Size", k("cmd+0"), k("ctrl+0"))
	return list
}
