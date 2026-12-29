// Code generated from Ghostty's src/terminal/Terminal.zig (3aec13b). DO NOT EDIT.
// Copyright (c) 2024 Mitchell Hashimoto, Ghostty contributors. MIT License,
// see testdata/ghostty/LICENSE.

package vt

import "testing"

var ghosttyTests = []ghosttyTest{
	{"resize resets synchronized output", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{cols: 10, rows: 5, scrollback: 5000})
		t.modes[modeSynchronized] = true
		t.Resize(10, 5, 0, 0)
		check(tt, !t.modes[modeSynchronized])
	}},
	{"resize updates pixels without changing cell dimensions", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{cols: 10, rows: 5, scrollback: 5000})
		t.Resize(10, 5, 9, 18)
		equal(tt, t.widthPx(), 90)
		equal(tt, t.heightPx(), 90)
	}},
	{"setCursorPos saturates overflowing origin offsets", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{cols: 10, rows: 10, scrollback: 5000})
		t.top, t.bottom, t.left, t.right = 2, 7, 3, 8
		t.modes[modeOrigin] = true
		t.setCursorPos((1<<32 - 1), (1<<32 - 1))
		equal(tt, t.scr.cur.x, 8)
		equal(tt, t.scr.cur.y, 7)
	}},
	{"input with no control characters", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{cols: 40, rows: 40, scrollback: 5000})
		for _, c := range "hello" {
			_ = c
			t.gtPrint(c)
		}
		equal(tt, t.scr.cur.y, 0)
		equal(tt, t.scr.cur.x, 5)
		{
			str := t.plain()
			equal(tt, str, "hello")
		}
		// try testing.expect(t.isDirty(.{ .screen = .{ .x = 5, .y = 0 } }))
		// try testing.expect(!t.isDirty(.{ .screen = .{ .x = 5, .y = 1 } }))
	}},
	{"input with basic wraparound", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{cols: 5, rows: 40, scrollback: 5000})
		for _, c := range "helloworldabc12" {
			_ = c
			t.gtPrint(c)
		}
		equal(tt, t.scr.cur.y, 2)
		equal(tt, t.scr.cur.x, 4)
		check(tt, t.scr.cur.pending)
		{
			str := t.plain()
			equal(tt, str, "hello\nworld\nabc12")
		}
	}},
	{"input that forces scroll", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{cols: 1, rows: 5, scrollback: 5000})
		for _, c := range "abcdef" {
			_ = c
			t.gtPrint(c)
		}
		equal(tt, t.scr.cur.y, 4)
		equal(tt, t.scr.cur.x, 0)
		{
			str := t.plain()
			equal(tt, str, "b\nc\nd\ne\nf")
		}
	}},
	{"zero-width character at start", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{cols: 80, rows: 80, scrollback: 5000})
		t.gtPrint(0x200D)
		equal(tt, t.scr.cur.y, 0)
		equal(tt, t.scr.cur.x, 0)
		// try testing.expect(!t.isDirty(.{ .screen = .{ .x = 0, .y = 0 } }))
	}},
	{"zero-width character attaches to pending wrap cell", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{cols: 2, rows: 2, scrollback: 5000})
		t.modes[modeGraphemes] = false
		t.gtPrint('x')
		t.gtPrint('å')
		t.gtPrint(0x0332)
		str := t.plain()
		equal(tt, str, "xå̲")
	}},
	{"print wide char", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{cols: 80, rows: 80, scrollback: 5000})
		t.gtPrint(0x1F600)
		equal(tt, t.scr.cur.y, 0)
		equal(tt, t.scr.cur.x, 2)
		{
			list_cell := t.cellAt("screen", 0, 0)
			_ = list_cell
			cell := list_cell.cell
			_ = cell
			equal(tt, cell.cp(), 0x1F600)
			equal(tt, cell.wide(), Wide)
		}
		{
			list_cell := t.cellAt("screen", 1, 0)
			_ = list_cell
			cell := list_cell.cell
			_ = cell
			equal(tt, cell.wide(), SpacerTail)
		}
		// try testing.expect(t.isDirty(.{ .screen = .{ .x = 0, .y = 0 } }))
	}},
	{"print wide char at edge creates spacer head", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{cols: 10, rows: 10, scrollback: 5000})
		t.setCursorPos(1, 10)
		t.gtPrint(0x1F600)
		equal(tt, t.scr.cur.y, 1)
		equal(tt, t.scr.cur.x, 2)
		{
			list_cell := t.cellAt("screen", 9, 0)
			_ = list_cell
			cell := list_cell.cell
			_ = cell
			equal(tt, cell.wide(), SpacerHead)
		}
		{
			list_cell := t.cellAt("screen", 0, 1)
			_ = list_cell
			cell := list_cell.cell
			_ = cell
			equal(tt, cell.cp(), 0x1F600)
			equal(tt, cell.wide(), Wide)
		}
		{
			list_cell := t.cellAt("screen", 1, 1)
			_ = list_cell
			cell := list_cell.cell
			_ = cell
			equal(tt, cell.wide(), SpacerTail)
		}
		// try testing.expect(t.isDirty(.{ .screen = .{ .x = 0, .y = 0 } }))
		// try testing.expect(t.isDirty(.{ .screen = .{ .x = 0, .y = 1 } }))
	}},
	{"print wide char in single-width terminal", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{cols: 1, rows: 80, scrollback: 5000})
		t.gtPrint(0x1F600)
		equal(tt, t.scr.cur.y, 0)
		equal(tt, t.scr.cur.x, 0)
		check(tt, t.scr.cur.pending)
		{
			list_cell := t.cellAt("screen", 0, 0)
			_ = list_cell
			cell := list_cell.cell
			_ = cell
			equal(tt, cell.cp(), 0)
			equal(tt, cell.wide(), Narrow)
		}
		// try testing.expect(t.isDirty(.{ .screen = .{ .x = 0, .y = 0 } }))
	}},
	{"print over wide char at 0,0", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{cols: 80, rows: 80, scrollback: 5000})
		t.gtPrint(0x1F600)
		t.setCursorPos(0, 0)
		t.gtPrint('A')
		equal(tt, t.scr.cur.y, 0)
		equal(tt, t.scr.cur.x, 1)
		{
			list_cell := t.cellAt("screen", 0, 0)
			_ = list_cell
			cell := list_cell.cell
			_ = cell
			equal(tt, cell.cp(), 'A')
			equal(tt, cell.wide(), Narrow)
		}
		{
			list_cell := t.cellAt("screen", 1, 0)
			_ = list_cell
			cell := list_cell.cell
			_ = cell
			equal(tt, cell.cp(), 0)
			equal(tt, cell.wide(), Narrow)
		}
		// try testing.expect(t.isDirty(.{ .screen = .{ .x = 0, .y = 0 } }))
		// try testing.expect(!t.isDirty(.{ .screen = .{ .x = 0, .y = 1 } }))
	}},
	{"print over wide char at col 0 corrupts previous row", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{cols: 10, rows: 3, scrollback: 5000})
		for range upTo(0, 10) {
			t.gtPrint(0x4E2D)
		}
		t.setCursorPos(2, 1)
		t.gtPrint('A')
		{
			list_cell := t.cellAt("screen", 0, 1)
			_ = list_cell
			equal(tt, list_cell.cell.wide(), Narrow)
		}
		{
			list_cell := t.cellAt("screen", 8, 0)
			_ = list_cell
			equal(tt, list_cell.cell.wide(), Wide)
		}
		{
			list_cell := t.cellAt("screen", 9, 0)
			_ = list_cell
			equal(tt, list_cell.cell.wide(), SpacerTail)
		}
	}},
	{"print over wide spacer tail", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{rows: 5, cols: 5, scrollback: 5000})
		t.gtPrint('橋')
		t.setCursorPos(1, 2)
		t.gtPrint('X')
		{
			list_cell := t.cellAt("screen", 0, 0)
			_ = list_cell
			cell := list_cell.cell
			_ = cell
			equal(tt, cell.cp(), 0)
			equal(tt, cell.wide(), Narrow)
		}
		{
			list_cell := t.cellAt("screen", 1, 0)
			_ = list_cell
			cell := list_cell.cell
			_ = cell
			equal(tt, cell.cp(), 'X')
			equal(tt, cell.wide(), Narrow)
		}
		{
			str := t.plain()
			equal(tt, str, " X")
		}
		// try testing.expect(t.isDirty(.{ .screen = .{ .x = 0, .y = 0 } }))
	}},
	{"print multicodepoint grapheme, disabled mode 2027", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{cols: 80, rows: 80, scrollback: 5000})
		t.gtPrint(0x1F468)
		t.gtPrint(0x200D)
		t.gtPrint(0x1F469)
		t.gtPrint(0x200D)
		t.gtPrint(0x1F467)
		equal(tt, t.scr.cur.y, 0)
		equal(tt, t.scr.cur.x, 6)
		{
			list_cell := t.cellAt("screen", 0, 0)
			_ = list_cell
			cell := list_cell.cell
			_ = cell
			equal(tt, cell.cp(), 0x1F468)
			check(tt, cell.hasGrapheme())
			equal(tt, cell.wide(), Wide)
			cps := cell.rest()
			_ = cps
			equal(tt, len(cps), 1)
		}
		{
			list_cell := t.cellAt("screen", 1, 0)
			_ = list_cell
			cell := list_cell.cell
			_ = cell
			equal(tt, cell.cp(), 0)
			check(tt, !cell.hasGrapheme())
			equal(tt, cell.wide(), SpacerTail)
			check(tt, !cell.hasGrapheme())
		}
		{
			list_cell := t.cellAt("screen", 2, 0)
			_ = list_cell
			cell := list_cell.cell
			_ = cell
			equal(tt, cell.cp(), 0x1F469)
			check(tt, cell.hasGrapheme())
			equal(tt, cell.wide(), Wide)
			cps := cell.rest()
			_ = cps
			equal(tt, len(cps), 1)
		}
		{
			list_cell := t.cellAt("screen", 3, 0)
			_ = list_cell
			cell := list_cell.cell
			_ = cell
			equal(tt, cell.cp(), 0)
			check(tt, !cell.hasGrapheme())
			equal(tt, cell.wide(), SpacerTail)
			check(tt, !cell.hasGrapheme())
		}
		{
			list_cell := t.cellAt("screen", 4, 0)
			_ = list_cell
			cell := list_cell.cell
			_ = cell
			equal(tt, cell.cp(), 0x1F467)
			check(tt, !cell.hasGrapheme())
			equal(tt, cell.wide(), Wide)
			check(tt, !cell.hasGrapheme())
		}
		{
			list_cell := t.cellAt("screen", 5, 0)
			_ = list_cell
			cell := list_cell.cell
			_ = cell
			equal(tt, cell.cp(), 0)
			check(tt, !cell.hasGrapheme())
			equal(tt, cell.wide(), SpacerTail)
			check(tt, !cell.hasGrapheme())
		}
		// try testing.expect(t.isDirty(.{ .screen = .{ .x = 0, .y = 0 } }))
	}},
	{"enabling grapheme mode handles stored breaks", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{cols: 5, rows: 1, scrollback: 5000})
		t.modes[modeGraphemes] = false
		t.gtPrint('a')
		t.gtPrint(0x200B)
		t.modes[modeGraphemes] = true
		t.gtPrint(0x0301)
		str := t.plain()
		equal(tt, str, "a\xE2\x80\x8B\xCC\x81")
	}},
	{"VS16 doesn't make character with 2027 disabled", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{rows: 5, cols: 5, scrollback: 5000})
		t.modes[modeGraphemes] = false
		t.gtPrint(0x2764)
		t.gtPrint(0xFE0F)
		{
			str := t.plain()
			equal(tt, str, "❤️")
		}
		{
			list_cell := t.cellAt("screen", 0, 0)
			_ = list_cell
			cell := list_cell.cell
			_ = cell
			equal(tt, cell.cp(), 0x2764)
			check(tt, cell.hasGrapheme())
			equal(tt, cell.wide(), Narrow)
			cps := cell.rest()
			_ = cps
			equal(tt, len(cps), 1)
		}
	}},
	{"print invalid VS16 non-grapheme", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{cols: 80, rows: 80, scrollback: 5000})
		t.gtPrint('x')
		t.gtPrint(0xFE0F)
		equal(tt, t.scr.cur.y, 0)
		equal(tt, t.scr.cur.x, 1)
		{
			list_cell := t.cellAt("screen", 0, 0)
			_ = list_cell
			cell := list_cell.cell
			_ = cell
			equal(tt, cell.cp(), 'x')
			check(tt, !cell.hasGrapheme())
			equal(tt, cell.wide(), Narrow)
		}
		{
			list_cell := t.cellAt("screen", 1, 0)
			_ = list_cell
			cell := list_cell.cell
			_ = cell
			equal(tt, cell.cp(), 0)
		}
	}},
	{"variation selectors apply to preceding codepoint", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{cols: 5, rows: 5, scrollback: 5000})
		t.modes[modeGraphemes] = true
		t.gtPrint(0x1F3F4)
		t.gtPrint(0x200D)
		t.gtPrint(0x2620)
		t.gtPrint(0xFE0F)
		list_cell := t.cellAt("screen", 0, 0)
		_ = list_cell
		cell := list_cell.cell
		_ = cell
		equal(tt, cell.cp(), 0x1F3F4)
		check(tt, cell.hasGrapheme())
		equal(tt, cell.rest(), []rune{0x200D, 0x2620, 0xFE0F})
	}},
	{"print multicodepoint grapheme, mode 2027", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{cols: 80, rows: 80, scrollback: 5000})
		t.modes[modeGraphemes] = true
		t.gtPrint(0x1F468)
		t.gtPrint(0x200D)
		t.gtPrint(0x1F469)
		t.gtPrint(0x200D)
		t.gtPrint(0x1F467)
		equal(tt, t.scr.cur.y, 0)
		equal(tt, t.scr.cur.x, 2)
		// try testing.expect(t.isDirty(.{ .screen = .{ .x = 0, .y = 0 } }))
		{
			list_cell := t.cellAt("screen", 0, 0)
			_ = list_cell
			cell := list_cell.cell
			_ = cell
			equal(tt, cell.cp(), 0x1F468)
			check(tt, cell.hasGrapheme())
			equal(tt, cell.wide(), Wide)
			cps := cell.rest()
			_ = cps
			equal(tt, len(cps), 4)
		}
		{
			list_cell := t.cellAt("screen", 1, 0)
			_ = list_cell
			cell := list_cell.cell
			_ = cell
			equal(tt, cell.cp(), 0)
			check(tt, !cell.hasGrapheme())
			equal(tt, cell.wide(), SpacerTail)
		}
	}},
	{"keypad sequence VS15", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{cols: 80, rows: 80, scrollback: 5000})
		t.modes[modeGraphemes] = true
		t.gtPrint(0x23)
		t.gtPrint(0xFE0E)
		equal(tt, t.scr.cur.y, 0)
		equal(tt, t.scr.cur.x, 1)
		// try testing.expect(t.isDirty(.{ .screen = .{ .x = 0, .y = 0 } }))
		{
			list_cell := t.cellAt("screen", 0, 0)
			_ = list_cell
			cell := list_cell.cell
			_ = cell
			equal(tt, cell.cp(), 0x23)
			check(tt, cell.hasGrapheme())
			equal(tt, cell.wide(), Narrow)
		}
	}},
	{"keypad sequence VS16", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{cols: 80, rows: 80, scrollback: 5000})
		t.modes[modeGraphemes] = true
		t.gtPrint(0x23)
		t.gtPrint(0xFE0F)
		equal(tt, t.scr.cur.y, 0)
		equal(tt, t.scr.cur.x, 2)
		// try testing.expect(t.isDirty(.{ .screen = .{ .x = 0, .y = 0 } }))
		{
			list_cell := t.cellAt("screen", 0, 0)
			_ = list_cell
			cell := list_cell.cell
			_ = cell
			equal(tt, cell.cp(), 0x23)
			check(tt, cell.hasGrapheme())
			equal(tt, cell.wide(), Wide)
		}
	}},
	{"Fitzpatrick skin tone next valid base", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{cols: 80, rows: 80, scrollback: 5000})
		t.modes[modeGraphemes] = true
		t.gtPrint(0x1F44B)
		t.gtPrint(0x1F3FF)
		equal(tt, t.scr.cur.y, 0)
		equal(tt, t.scr.cur.x, 2)
		// try testing.expect(t.isDirty(.{ .screen = .{ .x = 0, .y = 0 } }))
		{
			list_cell := t.cellAt("screen", 0, 0)
			_ = list_cell
			cell := list_cell.cell
			_ = cell
			equal(tt, cell.cp(), 0x1F44B)
			check(tt, cell.hasGrapheme())
			equal(tt, cell.wide(), Wide)
		}
	}},
	{"Fitzpatrick skin tone next to non-base", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{cols: 80, rows: 80, scrollback: 5000})
		t.modes[modeGraphemes] = true
		t.gtPrint(0x22)
		t.gtPrint(0x1F3FF)
		t.gtPrint(0x22)
		equal(tt, t.scr.cur.y, 0)
		equal(tt, t.scr.cur.x, 4)
		// try testing.expect(t.isDirty(.{ .screen = .{ .x = 0, .y = 0 } }))
		{
			list_cell := t.cellAt("screen", 0, 0)
			_ = list_cell
			cell := list_cell.cell
			_ = cell
			equal(tt, cell.cp(), 0x22)
			check(tt, !cell.hasGrapheme())
			equal(tt, cell.wide(), Narrow)
		}
		{
			list_cell := t.cellAt("screen", 1, 0)
			_ = list_cell
			cell := list_cell.cell
			_ = cell
			equal(tt, cell.cp(), 0x1F3FF)
			check(tt, !cell.hasGrapheme())
			equal(tt, cell.wide(), Wide)
		}
		{
			list_cell := t.cellAt("screen", 3, 0)
			_ = list_cell
			cell := list_cell.cell
			_ = cell
			equal(tt, cell.cp(), 0x22)
			check(tt, !cell.hasGrapheme())
			equal(tt, cell.wide(), Narrow)
		}
	}},
	{"multicodepoint grapheme marks dirty on every codepoint", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{cols: 80, rows: 80, scrollback: 5000})
		t.modes[modeGraphemes] = true
		t.gtPrint(0x1F468)
		// try testing.expect(t.isDirty(.{ .screen = .{ .x = 0, .y = 0 } }))
		// t.clearDirty()
		t.gtPrint(0x200D)
		// try testing.expect(t.isDirty(.{ .screen = .{ .x = 0, .y = 0 } }))
		// t.clearDirty()
		t.gtPrint(0x1F469)
		// try testing.expect(t.isDirty(.{ .screen = .{ .x = 0, .y = 0 } }))
		// t.clearDirty()
		t.gtPrint(0x200D)
		// try testing.expect(t.isDirty(.{ .screen = .{ .x = 0, .y = 0 } }))
		// t.clearDirty()
		t.gtPrint(0x1F467)
		// try testing.expect(t.isDirty(.{ .screen = .{ .x = 0, .y = 0 } }))
		equal(tt, t.scr.cur.y, 0)
		equal(tt, t.scr.cur.x, 2)
	}},
	{"VS15 to make narrow character", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{rows: 5, cols: 5, scrollback: 5000})
		t.modes[modeGraphemes] = true
		t.gtPrint(0x2614)
		// try testing.expect(t.isDirty(.{ .screen = .{ .x = 0, .y = 0 } }))
		// t.clearDirty()
		equal(tt, t.scr.cur.y, 0)
		equal(tt, t.scr.cur.x, 2)
		t.gtPrint(0xFE0E)
		// try testing.expect(t.isDirty(.{ .screen = .{ .x = 0, .y = 0 } }))
		// t.clearDirty()
		equal(tt, t.scr.cur.y, 0)
		equal(tt, t.scr.cur.x, 1)
		{
			str := t.plain()
			equal(tt, str, "☔︎")
		}
		{
			list_cell := t.cellAt("screen", 0, 0)
			_ = list_cell
			cell := list_cell.cell
			_ = cell
			equal(tt, cell.cp(), 0x2614)
			check(tt, cell.hasGrapheme())
			equal(tt, cell.wide(), Narrow)
			cps := cell.rest()
			_ = cps
			equal(tt, len(cps), 1)
		}
	}},
	{"VS15 on already narrow emoji", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{rows: 5, cols: 5, scrollback: 5000})
		t.modes[modeGraphemes] = true
		t.gtPrint(0x26C8)
		// try testing.expect(t.isDirty(.{ .screen = .{ .x = 0, .y = 0 } }))
		// t.clearDirty()
		t.gtPrint(0xFE0E)
		// try testing.expect(t.isDirty(.{ .screen = .{ .x = 0, .y = 0 } }))
		// t.clearDirty()
		equal(tt, t.scr.cur.y, 0)
		equal(tt, t.scr.cur.x, 1)
		{
			str := t.plain()
			equal(tt, str, "⛈︎")
		}
		{
			list_cell := t.cellAt("screen", 0, 0)
			_ = list_cell
			cell := list_cell.cell
			_ = cell
			equal(tt, cell.cp(), 0x26C8)
			check(tt, cell.hasGrapheme())
			equal(tt, cell.wide(), Narrow)
			cps := cell.rest()
			_ = cps
			equal(tt, len(cps), 1)
		}
	}},
	{"print invalid VS15 following emoji is wide", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{cols: 80, rows: 80, scrollback: 5000})
		t.modes[modeGraphemes] = true
		t.gtPrint('\U0001f9e0')
		t.gtPrint(0xFE0E)
		equal(tt, t.scr.cur.y, 0)
		equal(tt, t.scr.cur.x, 2)
		{
			list_cell := t.cellAt("screen", 0, 0)
			_ = list_cell
			cell := list_cell.cell
			_ = cell
			equal(tt, cell.cp(), '\U0001f9e0')
			check(tt, !cell.hasGrapheme())
			equal(tt, cell.wide(), Wide)
		}
		{
			list_cell := t.cellAt("screen", 1, 0)
			_ = list_cell
			cell := list_cell.cell
			_ = cell
			equal(tt, cell.cp(), 0)
			equal(tt, cell.wide(), SpacerTail)
		}
	}},
	{"print invalid VS15 in emoji ZWJ sequence", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{cols: 80, rows: 80, scrollback: 5000})
		t.modes[modeGraphemes] = true
		t.gtPrint('\U0001f469')
		t.gtPrint(0xFE0E)
		t.gtPrint('\U0000200d')
		t.gtPrint('\U0001f466')
		equal(tt, t.scr.cur.y, 0)
		equal(tt, t.scr.cur.x, 2)
		{
			list_cell := t.cellAt("screen", 0, 0)
			_ = list_cell
			cell := list_cell.cell
			_ = cell
			equal(tt, cell.cp(), '\U0001f469')
			check(tt, cell.hasGrapheme())
			// not translated: try testing.expectEqualSlices(u21, &.{ '\u{200D}', '\u{1F466}' }, list_cell.node.page().lookupGrapheme(cell).?)
			equal(tt, cell.wide(), Wide)
		}
		{
			list_cell := t.cellAt("screen", 1, 0)
			_ = list_cell
			cell := list_cell.cell
			_ = cell
			equal(tt, cell.cp(), 0)
			equal(tt, cell.wide(), SpacerTail)
		}
	}},
	{"VS15 to make narrow character with pending wrap", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{rows: 5, cols: 4, scrollback: 5000})
		t.modes[modeGraphemes] = true
		check(tt, t.modes[modeWrap])
		t.gtPrint(0x1F34B)
		t.gtPrint(0x2614)
		// try testing.expect(t.isDirty(.{ .screen = .{ .x = 0, .y = 0 } }))
		// t.clearDirty()
		equal(tt, t.scr.cur.y, 0)
		equal(tt, t.scr.cur.x, 3)
		check(tt, t.scr.cur.pending)
		t.gtPrint(0xFE0E)
		// try testing.expect(t.isDirty(.{ .screen = .{ .x = 0, .y = 0 } }))
		// t.clearDirty()
		equal(tt, t.scr.cur.y, 0)
		equal(tt, t.scr.cur.x, 3)
		check(tt, !t.scr.cur.pending)
		{
			str := t.plain()
			equal(tt, str, "🍋☔︎")
		}
		{
			list_cell := t.cellAt("screen", 2, 0)
			_ = list_cell
			cell := list_cell.cell
			_ = cell
			equal(tt, cell.cp(), 0x2614)
			check(tt, cell.hasGrapheme())
			equal(tt, cell.wide(), Narrow)
			cps := cell.rest()
			_ = cps
			equal(tt, len(cps), 1)
		}
		{
			lemon_cell := t.cellAt("screen", 0, 0).cell
			_ = lemon_cell
			equal(tt, lemon_cell.cp(), 0x1F34B)
			equal(tt, lemon_cell.wide(), Wide)
			spacer_cell := t.cellAt("screen", 1, 0).cell
			_ = spacer_cell
			equal(tt, spacer_cell.cp(), 0)
			equal(tt, spacer_cell.wide(), SpacerTail)
		}
	}},
	{"VS15 narrows wide cell under cursor with wraparound disabled", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{rows: 5, cols: 5, scrollback: 5000})
		t.modes[modeGraphemes] = true
		t.modes[modeWrap] = false
		t.setCursorPos(1, 4)
		t.gtPrint(0x2614)
		t.modes[modeMargins] = true
		t.gtSideMargins(1, 4)
		t.setCursorPos(1, 4)
		t.gtPrint(0xFE0E)
		equal(tt, t.scr.cur.x, 3)
		check(tt, !t.scr.cur.pending)
		base := t.cellAt("screen", 3, 0).cell
		_ = base
		equal(tt, base.wide(), Narrow)
		check(tt, base.hasGrapheme())
		tail := t.cellAt("screen", 4, 0).cell
		_ = tail
		equal(tt, tail.wide(), Narrow)
	}},
	{"VS15 narrows wide cell under restored pending cursor", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{rows: 5, cols: 5, scrollback: 5000})
		t.modes[modeGraphemes] = true
		t.modes[modeMargins] = true
		t.gtSideMargins(1, 4)
		t.setCursorPos(1, 4)
		t.gtPrint('X')
		check(tt, t.scr.cur.pending)
		t.saveCursor()
		t.gtSideMargins(1, 5)
		t.setCursorPos(1, 4)
		t.gtPrint(0x2614)
		t.restoreCursor()
		check(tt, t.scr.cur.pending)
		t.gtPrint(0xFE0E)
		equal(tt, t.scr.cur.x, 4)
		check(tt, !t.scr.cur.pending)
		base := t.cellAt("screen", 3, 0).cell
		_ = base
		equal(tt, base.wide(), Narrow)
		check(tt, base.hasGrapheme())
		tail := t.cellAt("screen", 4, 0).cell
		_ = tail
		equal(tt, tail.wide(), Narrow)
	}},
	{"VS16 to make wide character on next line", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{rows: 5, cols: 3, scrollback: 5000})
		t.modes[modeGraphemes] = true
		t.cursorRight(2)
		t.gtPrint('#')
		equal(tt, t.scr.cur.x, 2)
		check(tt, t.scr.cur.pending)
		// try testing.expect(t.isDirty(.{ .screen = .{ .x = 2, .y = 0 } }))
		// t.clearDirty()
		t.gtPrint(0xFE0F)
		// try testing.expect(t.isDirty(.{ .screen = .{ .x = 2, .y = 0 } }))
		// t.clearDirty()
		equal(tt, t.scr.cur.y, 1)
		equal(tt, t.scr.cur.x, 2)
		check(tt, !t.scr.cur.pending)
		{
			list_cell := t.cellAt("screen", 2, 0)
			_ = list_cell
			cell := list_cell.cell
			_ = cell
			equal(tt, cell.cp(), 0)
			check(tt, !cell.hasGrapheme())
			equal(tt, cell.wide(), SpacerHead)
		}
		{
			list_cell := t.cellAt("screen", 0, 1)
			_ = list_cell
			cell := list_cell.cell
			_ = cell
			equal(tt, cell.cp(), '#')
			check(tt, cell.hasGrapheme())
			equal(tt, cell.rest(), []rune{0xFE0F})
			equal(tt, cell.wide(), Wide)
		}
		{
			list_cell := t.cellAt("screen", 1, 1)
			_ = list_cell
			cell := list_cell.cell
			_ = cell
			equal(tt, cell.cp(), 0)
			check(tt, !cell.hasGrapheme())
			equal(tt, cell.wide(), SpacerTail)
		}
	}},
	{"VS16 to make wide character on next line with hyperlink", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{rows: 5, cols: 3, scrollback: 5000})
		t.modes[modeGraphemes] = true
		t.gtLink("http://example.com", "")
		t.cursorRight(2)
		t.gtPrint('#')
		equal(tt, t.scr.cur.x, 2)
		check(tt, t.scr.cur.pending)
		t.gtPrint(0xFE0F)
		equal(tt, t.scr.cur.y, 1)
		equal(tt, t.scr.cur.x, 2)
		check(tt, !t.scr.cur.pending)
		{
			list_cell := t.cellAt("screen", 2, 0)
			_ = list_cell
			cell := list_cell.cell
			_ = cell
			equal(tt, cell.cp(), 0)
			equal(tt, cell.wide(), SpacerHead)
			check(tt, cell.hyperlink())
			check(tt, list_cell.row.wrap())
		}
		{
			list_cell := t.cellAt("screen", 0, 1)
			_ = list_cell
			cell := list_cell.cell
			_ = cell
			equal(tt, cell.cp(), '#')
			check(tt, cell.hasGrapheme())
			equal(tt, cell.rest(), []rune{0xFE0F})
			equal(tt, cell.wide(), Wide)
			check(tt, cell.hyperlink())
		}
		{
			list_cell := t.cellAt("screen", 1, 1)
			_ = list_cell
			cell := list_cell.cell
			_ = cell
			equal(tt, cell.cp(), 0)
			equal(tt, cell.wide(), SpacerTail)
			check(tt, cell.hyperlink())
		}
	}},
	{"grapheme transfer when widening wraps to the next line", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{rows: 5, cols: 3, scrollback: 5000})
		t.modes[modeGraphemes] = true
		t.cursorRight(2)
		t.gtPrint(0x263A)
		t.gtPrint(0x200D)
		t.gtPrint(0x2764)
		{
			list_cell := t.cellAt("screen", 2, 0)
			_ = list_cell
			equal(tt, list_cell.cell.wide(), SpacerHead)
			check(tt, list_cell.row.wrap())
		}
		{
			list_cell := t.cellAt("screen", 0, 1)
			_ = list_cell
			cell := list_cell.cell
			_ = cell
			equal(tt, cell.cp(), 0x263A)
			equal(tt, cell.wide(), Wide)
			equal(tt, cell.rest(), []rune{0x200D, 0x2764})
		}
		{
			list_cell := t.cellAt("screen", 1, 1)
			_ = list_cell
			equal(tt, list_cell.cell.wide(), SpacerTail)
		}
	}},
	{"VS16 to make wide character with pending wrap", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{rows: 5, cols: 3, scrollback: 5000})
		t.modes[modeGraphemes] = true
		t.cursorRight(1)
		t.gtPrint('#')
		equal(tt, t.scr.cur.x, 2)
		check(tt, !t.scr.cur.pending)
		t.gtPrint(0xFE0F)
		equal(tt, t.scr.cur.x, 2)
		equal(tt, t.scr.cur.y, 0)
		check(tt, t.scr.cur.pending)
		{
			list_cell := t.cellAt("screen", 1, 0)
			_ = list_cell
			cell := list_cell.cell
			_ = cell
			equal(tt, cell.cp(), '#')
			check(tt, cell.hasGrapheme())
			equal(tt, cell.rest(), []rune{0xFE0F})
			equal(tt, cell.wide(), Wide)
		}
		{
			list_cell := t.cellAt("screen", 2, 0)
			_ = list_cell
			cell := list_cell.cell
			_ = cell
			equal(tt, cell.cp(), 0)
			check(tt, !cell.hasGrapheme())
			equal(tt, cell.wide(), SpacerTail)
		}
	}},
	{"VS16 to make wide character with mode 2027", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{rows: 5, cols: 5, scrollback: 5000})
		t.modes[modeGraphemes] = true
		t.gtPrint(0x2764)
		// try testing.expect(t.isDirty(.{ .screen = .{ .x = 0, .y = 0 } }))
		// t.clearDirty()
		t.gtPrint(0xFE0F)
		// try testing.expect(t.isDirty(.{ .screen = .{ .x = 0, .y = 0 } }))
		// t.clearDirty()
		{
			str := t.plain()
			equal(tt, str, "❤️")
		}
		{
			list_cell := t.cellAt("screen", 0, 0)
			_ = list_cell
			cell := list_cell.cell
			_ = cell
			equal(tt, cell.cp(), 0x2764)
			check(tt, cell.hasGrapheme())
			equal(tt, cell.wide(), Wide)
			cps := cell.rest()
			_ = cps
			equal(tt, len(cps), 1)
		}
	}},
	{"VS16 repeated with mode 2027", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{rows: 5, cols: 5, scrollback: 5000})
		t.modes[modeGraphemes] = true
		t.gtPrint(0x2764)
		t.gtPrint(0xFE0F)
		t.gtPrint(0x2764)
		t.gtPrint(0xFE0F)
		// try testing.expect(t.isDirty(.{ .screen = .{ .x = 0, .y = 0 } }))
		{
			str := t.plain()
			equal(tt, str, "❤️❤️")
		}
		{
			list_cell := t.cellAt("screen", 0, 0)
			_ = list_cell
			cell := list_cell.cell
			_ = cell
			equal(tt, cell.cp(), 0x2764)
			check(tt, cell.hasGrapheme())
			equal(tt, cell.wide(), Wide)
			cps := cell.rest()
			_ = cps
			equal(tt, len(cps), 1)
		}
		{
			list_cell := t.cellAt("screen", 2, 0)
			_ = list_cell
			cell := list_cell.cell
			_ = cell
			equal(tt, cell.cp(), 0x2764)
			check(tt, cell.hasGrapheme())
			equal(tt, cell.wide(), Wide)
			cps := cell.rest()
			_ = cps
			equal(tt, len(cps), 1)
		}
	}},
	{"print invalid VS16 grapheme", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{cols: 80, rows: 80, scrollback: 5000})
		t.modes[modeGraphemes] = true
		t.gtPrint('x')
		t.gtPrint(0xFE0F)
		equal(tt, t.scr.cur.y, 0)
		equal(tt, t.scr.cur.x, 1)
		{
			list_cell := t.cellAt("screen", 0, 0)
			_ = list_cell
			cell := list_cell.cell
			_ = cell
			equal(tt, cell.cp(), 'x')
			check(tt, !cell.hasGrapheme())
			equal(tt, cell.wide(), Narrow)
		}
		{
			list_cell := t.cellAt("screen", 1, 0)
			_ = list_cell
			cell := list_cell.cell
			_ = cell
			equal(tt, cell.cp(), 0)
			equal(tt, cell.wide(), Narrow)
		}
	}},
	{"print invalid VS16 with second char", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{cols: 80, rows: 80, scrollback: 5000})
		t.modes[modeGraphemes] = true
		t.gtPrint('x')
		t.gtPrint(0xFE0F)
		t.gtPrint('y')
		equal(tt, t.scr.cur.y, 0)
		equal(tt, t.scr.cur.x, 2)
		{
			list_cell := t.cellAt("screen", 0, 0)
			_ = list_cell
			cell := list_cell.cell
			_ = cell
			equal(tt, cell.cp(), 'x')
			check(tt, !cell.hasGrapheme())
			equal(tt, cell.wide(), Narrow)
		}
		{
			list_cell := t.cellAt("screen", 1, 0)
			_ = list_cell
			cell := list_cell.cell
			_ = cell
			equal(tt, cell.cp(), 'y')
			check(tt, !cell.hasGrapheme())
			equal(tt, cell.wide(), Narrow)
		}
	}},
	{"print grapheme ò (o with nonspacing mark) should be narrow", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{rows: 5, cols: 5, scrollback: 5000})
		t.modes[modeGraphemes] = true
		t.gtPrint('o')
		t.gtPrint(0x0300)
		equal(tt, t.scr.cur.y, 0)
		equal(tt, t.scr.cur.x, 1)
		{
			list_cell := t.cellAt("screen", 0, 0)
			_ = list_cell
			cell := list_cell.cell
			_ = cell
			equal(tt, cell.cp(), 'o')
			check(tt, cell.hasGrapheme())
			equal(tt, cell.rest(), []rune{0x0300})
			equal(tt, cell.wide(), Narrow)
		}
	}},
	{"print Devanagari grapheme should be wide", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{rows: 5, cols: 5, scrollback: 5000})
		t.modes[modeGraphemes] = true
		t.gtPrint(0x0915)
		t.gtPrint(0x094D)
		t.gtPrint(0x200D)
		t.gtPrint(0x0937)
		equal(tt, t.scr.cur.y, 0)
		equal(tt, t.scr.cur.x, 2)
		{
			list_cell := t.cellAt("screen", 0, 0)
			_ = list_cell
			cell := list_cell.cell
			_ = cell
			equal(tt, cell.cp(), 0x0915)
			check(tt, cell.hasGrapheme())
			equal(tt, cell.rest(), []rune{0x094D, 0x200D, 0x0937})
			equal(tt, cell.wide(), Wide)
		}
		{
			list_cell := t.cellAt("screen", 1, 0)
			_ = list_cell
			cell := list_cell.cell
			_ = cell
			equal(tt, cell.wide(), SpacerTail)
		}
	}},
	{"print Devanagari grapheme should be wide on next line", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{rows: 5, cols: 3, scrollback: 5000})
		t.modes[modeGraphemes] = true
		t.cursorRight(2)
		t.gtPrint(0x0915)
		t.gtPrint(0x094D)
		t.gtPrint(0x200D)
		equal(tt, t.scr.cur.x, 2)
		check(tt, t.scr.cur.pending)
		t.gtPrint(0x0937)
		equal(tt, t.scr.cur.y, 1)
		equal(tt, t.scr.cur.x, 2)
		check(tt, !t.scr.cur.pending)
		{
			list_cell := t.cellAt("screen", 2, 0)
			_ = list_cell
			cell := list_cell.cell
			_ = cell
			equal(tt, cell.cp(), 0)
			check(tt, !cell.hasGrapheme())
			equal(tt, cell.wide(), SpacerHead)
		}
		{
			list_cell := t.cellAt("screen", 0, 1)
			_ = list_cell
			cell := list_cell.cell
			_ = cell
			equal(tt, cell.cp(), 0x0915)
			check(tt, cell.hasGrapheme())
			equal(tt, cell.rest(), []rune{0x094D, 0x200D, 0x0937})
			equal(tt, cell.wide(), Wide)
		}
		{
			list_cell := t.cellAt("screen", 1, 1)
			_ = list_cell
			cell := list_cell.cell
			_ = cell
			equal(tt, cell.wide(), SpacerTail)
		}
	}},
	{"print invalid VS16 with second char (combining)", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{cols: 80, rows: 80, scrollback: 5000})
		t.modes[modeGraphemes] = true
		t.gtPrint('n')
		t.gtPrint(0xFE0F)
		t.gtPrint(0x0303)
		equal(tt, t.scr.cur.y, 0)
		equal(tt, t.scr.cur.x, 1)
		{
			list_cell := t.cellAt("screen", 0, 0)
			_ = list_cell
			cell := list_cell.cell
			_ = cell
			equal(tt, cell.cp(), 'n')
			check(tt, cell.hasGrapheme())
			// not translated: try testing.expectEqualSlices(u21, &.{'\u{0303}'}, list_cell.node.page().lookupGrapheme(cell).?)
			equal(tt, cell.wide(), Narrow)
		}
		{
			list_cell := t.cellAt("screen", 1, 0)
			_ = list_cell
			cell := list_cell.cell
			_ = cell
			equal(tt, cell.cp(), 0)
			equal(tt, cell.wide(), Narrow)
		}
	}},
	{"overwrite grapheme should clear grapheme data", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{rows: 5, cols: 5, scrollback: 5000})
		t.modes[modeGraphemes] = true
		t.gtPrint(0x26C8)
		t.gtPrint(0xFE0E)
		// try testing.expect(t.isDirty(.{ .screen = .{ .x = 0, .y = 0 } }))
		// t.clearDirty()
		t.setCursorPos(1, 1)
		t.gtPrint('A')
		// try testing.expect(t.isDirty(.{ .screen = .{ .x = 0, .y = 0 } }))
		{
			str := t.plain()
			equal(tt, str, "A")
		}
		{
			list_cell := t.cellAt("screen", 0, 0)
			_ = list_cell
			cell := list_cell.cell
			_ = cell
			equal(tt, cell.cp(), 'A')
			check(tt, !cell.hasGrapheme())
			equal(tt, cell.wide(), Narrow)
		}
	}},
	{"overwrite multicodepoint grapheme clears grapheme data", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{cols: 10, rows: 10, scrollback: 5000})
		t.modes[modeGraphemes] = true
		t.gtPrint(0x1F468)
		t.gtPrint(0x200D)
		t.gtPrint(0x1F469)
		t.gtPrint(0x200D)
		t.gtPrint(0x1F467)
		equal(tt, t.scr.cur.y, 0)
		equal(tt, t.scr.cur.x, 2)
		// try testing.expectEqual(@as(usize, 1), page.graphemeCount())
		t.setCursorPos(1, 1)
		// t.clearDirty()
		t.gtPrint('X')
		// try testing.expect(t.isDirty(.{ .screen = .{ .x = 0, .y = 0 } }))
		equal(tt, t.scr.cur.y, 0)
		equal(tt, t.scr.cur.x, 1)
		// try testing.expectEqual(@as(usize, 0), page.graphemeCount())
		{
			str := t.plain()
			equal(tt, str, "X")
		}
	}},
	{"overwrite multicodepoint grapheme tail clears grapheme data", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{cols: 10, rows: 10, scrollback: 5000})
		t.modes[modeGraphemes] = true
		t.gtPrint(0x1F468)
		t.gtPrint(0x200D)
		t.gtPrint(0x1F469)
		t.gtPrint(0x200D)
		t.gtPrint(0x1F467)
		equal(tt, t.scr.cur.y, 0)
		equal(tt, t.scr.cur.x, 2)
		// try testing.expectEqual(@as(usize, 1), page.graphemeCount())
		t.setCursorPos(1, 2)
		t.gtPrint('X')
		{
			str := t.plain()
			equal(tt, str, " X")
		}
		equal(tt, t.scr.cur.y, 0)
		equal(tt, t.scr.cur.x, 2)
		// try testing.expectEqual(@as(usize, 0), page.graphemeCount())
	}},
	{"print breaks valid grapheme cluster with Prepend + ASCII for speed", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{rows: 5, cols: 5, scrollback: 5000})
		t.modes[modeGraphemes] = true
		t.gtPrint('_')
		t.gtPrint(0x0600)
		t.gtPrint('1')
		equal(tt, t.scr.cur.y, 0)
		equal(tt, t.scr.cur.x, 3)
		{
			list_cell := t.cellAt("screen", 1, 0)
			_ = list_cell
			cell := list_cell.cell
			_ = cell
			equal(tt, cell.cp(), 0x0600)
			check(tt, !cell.hasGrapheme())
			equal(tt, cell.wide(), Narrow)
		}
		{
			list_cell := t.cellAt("screen", 2, 0)
			_ = list_cell
			cell := list_cell.cell
			_ = cell
			equal(tt, cell.cp(), '1')
			check(tt, !cell.hasGrapheme())
			equal(tt, cell.wide(), Narrow)
		}
	}},
	{"print charset", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{cols: 80, rows: 80, scrollback: 5000})
		t.designate(1, '0', 0)
		t.designate(2, '0', 0)
		t.designate(3, '0', 0)
		// try testing.expect(!t.isDirty(.{ .screen = .{ .x = 0, .y = 0 } }))
		t.gtPrint('`')
		t.designate(0, 'B', 0)
		t.gtPrint('`')
		t.designate(0, 'B', 0)
		t.gtPrint('`')
		t.designate(0, '0', 0)
		t.gtPrint('`')
		{
			str := t.plain()
			equal(tt, str, "```◆")
		}
		// try testing.expect(t.isDirty(.{ .screen = .{ .x = 0, .y = 0 } }))
	}},
	{"print charset outside of ASCII", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{cols: 80, rows: 80, scrollback: 5000})
		t.designate(1, '0', 0)
		t.designate(2, '0', 0)
		t.designate(3, '0', 0)
		// try testing.expect(!t.isDirty(.{ .screen = .{ .x = 0, .y = 0 } }))
		t.designate(0, '0', 0)
		t.gtPrint('`')
		t.gtPrint(0x1F600)
		{
			str := t.plain()
			equal(tt, str, "◆😀")
		}
		// try testing.expect(t.isDirty(.{ .screen = .{ .x = 0, .y = 0 } }))
	}},
	{"print wide codepoint in a charset prints it unmapped", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{cols: 10, rows: 2, scrollback: 5000})
		t.designate(0, '0', 0)
		t.gtPrint('`')
		t.gtPrint(0x1F600)
		t.gtPrint('a')
		equal(tt, t.scr.cur.x, 4)
		cell := t.cellAt("screen", 1, 0).cell
		_ = cell
		equal(tt, cell.cp(), 0x1F600)
		equal(tt, cell.wide(), Wide)
		{
			str := t.plain()
			equal(tt, str, "◆😀▒")
		}
	}},
	{"print single shift is used up by a combining character", func(tt *testing.T) {
		for _, cluster := range []bool{false, true} {
			_ = cluster
			t := newGhostty(tt, gtOpts{cols: 10, rows: 2, scrollback: 5000})
			t.modes[modeGraphemes] = cluster
			t.designate(2, 'A', 0)
			t.gtPrint('#')
			t.gtInvoke("GL", 2, true)
			t.gtPrint(0x0301)
			// not translated: try testing.expectEqual(null, t.screens.active.charset.single_shift)
			t.gtPrint('#')
			equal(tt, t.scr.cur.x, 2)
			cell := t.cellAt("screen", 1, 0).cell
			_ = cell
			equal(tt, cell.cp(), '#')
		}
	}},
	{"VS16 moving a character to the next line keeps it unmapped", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{cols: 3, rows: 5, scrollback: 5000})
		t.modes[modeGraphemes] = true
		t.cursorRight(2)
		t.gtPrint('#')
		t.designate(0, 'A', 0)
		t.gtPrint(0xFE0F)
		cell := t.cellAt("screen", 0, 1).cell
		_ = cell
		equal(tt, cell.cp(), '#')
		equal(tt, cell.wide(), Wide)
	}},
	{"print invoke charset", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{cols: 80, rows: 80, scrollback: 5000})
		t.designate(1, '0', 0)
		t.gtPrint('`')
		// t.clearDirty()
		t.gtInvoke("GL", 1, false)
		// try testing.expect(!t.isDirty(.{ .screen = .{ .x = 0, .y = 0 } }))
		t.gtPrint('`')
		// try testing.expect(t.isDirty(.{ .screen = .{ .x = 0, .y = 0 } }))
		t.gtPrint('`')
		t.gtInvoke("GL", 0, false)
		t.gtPrint('`')
		{
			str := t.plain()
			equal(tt, str, "`◆◆`")
		}
	}},
	{"print invoke charset single", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{cols: 80, rows: 80, scrollback: 5000})
		t.designate(1, '0', 0)
		t.gtPrint('`')
		t.gtInvoke("GL", 1, true)
		t.gtPrint('`')
		t.gtPrint('`')
		{
			str := t.plain()
			equal(tt, str, "`◆`")
		}
	}},
	{"soft wrap", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{cols: 3, rows: 80, scrollback: 5000})
		for _, c := range "hello" {
			_ = c
			t.gtPrint(c)
		}
		equal(tt, t.scr.cur.y, 1)
		equal(tt, t.scr.cur.x, 2)
		{
			str := t.plain()
			equal(tt, str, "hel\nlo")
		}
	}},
	{"soft wrap with semantic prompt", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{cols: 3, rows: 80, scrollback: 5000})
		t.Write([]byte("\x1b]133;P\a"))
		// try testing.expect(!t.isDirty(.{ .screen = .{ .x = 0, .y = 0 } }))
		for _, c := range "hello" {
			_ = c
			t.gtPrint(c)
		}
		{
			list_cell := t.cellAt("screen", 0, 0)
			_ = list_cell
			equal(tt, list_cell.row.semantic(), "prompt")
		}
		{
			list_cell := t.cellAt("screen", 0, 1)
			_ = list_cell
			equal(tt, list_cell.row.semantic(), "prompt_continuation")
		}
	}},
	{"disabled wraparound with wide char and one space", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{rows: 5, cols: 5, scrollback: 5000})
		t.modes[modeWrap] = false
		t.gtString("AAAA")
		// t.clearDirty()
		t.gtPrint(0x1F6A8)
		equal(tt, t.scr.cur.y, 0)
		equal(tt, t.scr.cur.x, 4)
		{
			str := t.plain()
			equal(tt, str, "AAAA")
		}
		{
			list_cell := t.cellAt("screen", 4, 0)
			_ = list_cell
			cell := list_cell.cell
			_ = cell
			equal(tt, cell.cp(), 0)
			equal(tt, cell.wide(), Narrow)
		}
		// try testing.expect(!t.isDirty(.{ .screen = .{ .x = 0, .y = 0 } }))
	}},
	{"disabled wraparound with wide char and no space", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{rows: 5, cols: 5, scrollback: 5000})
		t.modes[modeWrap] = false
		t.gtString("AAAAA")
		// t.clearDirty()
		t.gtPrint(0x1F6A8)
		equal(tt, t.scr.cur.y, 0)
		equal(tt, t.scr.cur.x, 4)
		{
			str := t.plain()
			equal(tt, str, "AAAAA")
		}
		{
			list_cell := t.cellAt("screen", 4, 0)
			_ = list_cell
			cell := list_cell.cell
			_ = cell
			equal(tt, cell.cp(), 'A')
			equal(tt, cell.wide(), Narrow)
		}
		// try testing.expect(!t.isDirty(.{ .screen = .{ .x = 0, .y = 0 } }))
	}},
	{"disabled wraparound with wide grapheme and half space", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{rows: 5, cols: 5, scrollback: 5000})
		t.modes[modeGraphemes] = true
		t.modes[modeWrap] = false
		t.gtString("AAAA")
		t.gtPrint(0x2764)
		// t.clearDirty()
		t.gtPrint(0xFE0F)
		equal(tt, t.scr.cur.y, 0)
		equal(tt, t.scr.cur.x, 4)
		{
			str := t.plain()
			equal(tt, str, "AAAA❤")
		}
		{
			list_cell := t.cellAt("screen", 4, 0)
			_ = list_cell
			cell := list_cell.cell
			_ = cell
			equal(tt, cell.cp(), '❤')
			equal(tt, cell.wide(), Narrow)
		}
		// try testing.expect(!t.isDirty(.{ .screen = .{ .x = 0, .y = 0 } }))
	}},
	{"print with wraparound disabled clears pending wrap after CBT", func(tt *testing.T) {
		for _, wrap_on_fill := range []bool{true, false} {
			_ = wrap_on_fill
			t := newGhostty(tt, gtOpts{rows: 2, cols: 6, scrollback: 5000})
			t.modes[modeWrap] = wrap_on_fill
			t.gtString("abcdef")
			t.modes[modeWrap] = false
			t.tabBack1()
			check(tt, t.scr.cur.pending)
			t.gtPrint('x')
			check(tt, !t.scr.cur.pending)
			t.modes[modeWrap] = true
			t.gtPrint('y')
			equal(tt, t.scr.cur.y, 0)
			equal(tt, t.scr.cur.x, 2)
			str := t.plain()
			equal(tt, str, "xycdef")
		}
	}},
	{"print right margin wrap", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{cols: 10, rows: 5, scrollback: 5000})
		t.gtString("123456789")
		t.modes[modeMargins] = true
		t.gtSideMargins(3, 5)
		t.setCursorPos(1, 5)
		t.gtString("XY")
		{
			str := t.plain()
			equal(tt, str, "1234X6789\n  Y")
		}
		{
			list_cell := t.cellAt("active", 0, 0)
			_ = list_cell
			row := list_cell.row
			_ = row
			check(tt, !row.wrap())
		}
	}},
	{"print right margin wrap dirty tracking", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{cols: 10, rows: 5, scrollback: 5000})
		t.gtString("123456789")
		t.modes[modeMargins] = true
		t.gtSideMargins(3, 5)
		t.setCursorPos(1, 5)
		// t.clearDirty()
		t.gtPrint('X')
		// try testing.expect(t.isDirty(.{ .screen = .{ .x = 4, .y = 0 } }))
		// try testing.expect(!t.isDirty(.{ .screen = .{ .x = 2, .y = 1 } }))
		// t.clearDirty()
		t.gtPrint('Y')
		// try testing.expect(t.isDirty(.{ .screen = .{ .x = 4, .y = 0 } }))
		// try testing.expect(t.isDirty(.{ .screen = .{ .x = 2, .y = 1 } }))
		{
			str := t.plain()
			equal(tt, str, "1234X6789\n  Y")
		}
	}},
	{"print right margin outside", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{cols: 10, rows: 5, scrollback: 5000})
		t.gtString("123456789")
		t.modes[modeMargins] = true
		t.gtSideMargins(3, 5)
		t.setCursorPos(1, 6)
		// t.clearDirty()
		t.gtString("XY")
		{
			str := t.plain()
			equal(tt, str, "12345XY89")
		}
		// try testing.expect(t.isDirty(.{ .screen = .{ .x = 5, .y = 0 } }))
	}},
	{"print right margin outside wrap", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{cols: 10, rows: 5, scrollback: 5000})
		t.gtString("123456789")
		t.modes[modeMargins] = true
		t.gtSideMargins(3, 5)
		t.setCursorPos(1, 10)
		t.gtString("XY")
		{
			str := t.plain()
			equal(tt, str, "123456789X\n  Y")
		}
	}},
	{"print wide after pending wrap from outside right margin", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{cols: 5, rows: 3, scrollback: 5000})
		t.modes[modeMargins] = true
		t.gtSideMargins(1, 2)
		t.setCursorPos(1, 4)
		t.gtPrint(' ')
		t.gtPrint(' ')
		equal(tt, t.scr.cur.x, 4)
		check(tt, t.scr.cur.pending)
		t.gtPrint(0x1F1E6)
		equal(tt, t.scr.cur.y, 1)
		equal(tt, t.scr.cur.x, 1)
		check(tt, t.scr.cur.pending)
		t.gtPrint('X')
		equal(tt, t.scr.cur.y, 2)
		equal(tt, t.scr.cur.x, 1)
		{
			str := t.plain()
			equal(tt, str, "     \n\U0001f1e6\nX")
		}
	}},
	{"print narrow after pending wrap from outside right margin", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{cols: 5, rows: 3, scrollback: 5000})
		t.modes[modeMargins] = true
		t.gtSideMargins(1, 2)
		t.setCursorPos(1, 5)
		t.gtPrint('A')
		check(tt, t.scr.cur.pending)
		t.gtPrint('B')
		equal(tt, t.scr.cur.y, 1)
		equal(tt, t.scr.cur.x, 1)
		check(tt, !t.scr.cur.pending)
		t.gtPrint('C')
		equal(tt, t.scr.cur.x, 1)
		check(tt, t.scr.cur.pending)
		t.gtPrint('D')
		equal(tt, t.scr.cur.y, 2)
		equal(tt, t.scr.cur.x, 1)
		{
			str := t.plain()
			equal(tt, str, "    A\nBC\nD")
		}
	}},
	{"print wide wrapping from outside right margin lands on margin", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{cols: 5, rows: 3, scrollback: 5000})
		t.modes[modeMargins] = true
		t.gtSideMargins(1, 2)
		t.setCursorPos(1, 5)
		t.gtPrint(0x1F1E6)
		equal(tt, t.scr.cur.y, 1)
		equal(tt, t.scr.cur.x, 1)
		check(tt, t.scr.cur.pending)
		{
			list_cell := t.cellAt("screen", 4, 0)
			_ = list_cell
			equal(tt, list_cell.cell.wide(), SpacerHead)
			check(tt, list_cell.row.wrap())
		}
	}},
	{"print grapheme widened at outside right margin wraps onto margin", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{cols: 5, rows: 3, scrollback: 5000})
		t.modes[modeGraphemes] = true
		t.modes[modeMargins] = true
		t.gtSideMargins(1, 2)
		t.setCursorPos(1, 5)
		t.gtPrint(0x261D)
		check(tt, t.scr.cur.pending)
		t.gtPrint(0xFE0F)
		equal(tt, t.scr.cur.y, 1)
		equal(tt, t.scr.cur.x, 1)
		check(tt, t.scr.cur.pending)
		{
			list_cell := t.cellAt("screen", 0, 1)
			_ = list_cell
			equal(tt, list_cell.cell.cp(), 0x261D)
			equal(tt, list_cell.cell.wide(), Wide)
		}
	}},
	{"print wide char at right margin does not create spacer head", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{cols: 10, rows: 10, scrollback: 5000})
		t.modes[modeMargins] = true
		t.gtSideMargins(3, 5)
		t.setCursorPos(1, 5)
		t.gtPrint(0x1F600)
		equal(tt, t.scr.cur.y, 1)
		equal(tt, t.scr.cur.x, 4)
		// try testing.expect(t.isDirty(.{ .screen = .{ .x = 4, .y = 0 } }))
		// try testing.expect(t.isDirty(.{ .screen = .{ .x = 4, .y = 1 } }))
		{
			list_cell := t.cellAt("screen", 4, 0)
			_ = list_cell
			cell := list_cell.cell
			_ = cell
			equal(tt, cell.cp(), 0)
			equal(tt, cell.wide(), Narrow)
			row := list_cell.row
			_ = row
			check(tt, !row.wrap())
		}
		{
			list_cell := t.cellAt("screen", 2, 1)
			_ = list_cell
			cell := list_cell.cell
			_ = cell
			equal(tt, cell.cp(), 0x1F600)
			equal(tt, cell.wide(), Wide)
		}
		{
			list_cell := t.cellAt("screen", 3, 1)
			_ = list_cell
			cell := list_cell.cell
			_ = cell
			equal(tt, cell.wide(), SpacerTail)
		}
	}},
	{"print with hyperlink", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{cols: 80, rows: 80, scrollback: 5000})
		t.gtLink("http://example.com", "")
		t.gtString("123456")
		for _, x := range upTo(0, 6) {
			_ = x
			list_cell := t.cellAt("screen", x, 0)
			_ = list_cell
			row := list_cell.row
			_ = row
			check(tt, row.hyperlink())
			cell := list_cell.cell
			_ = cell
			check(tt, cell.hyperlink())
			id := cell.linkID()
			_ = id
			equal(tt, id, 1)
		}
		// try testing.expect(t.isDirty(.{ .screen = .{ .x = 0, .y = 0 } }))
	}},
	{"print over cell with same hyperlink", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{cols: 80, rows: 80, scrollback: 5000})
		t.gtLink("http://example.com", "")
		t.gtString("123456")
		t.setCursorPos(1, 1)
		t.gtString("123456")
		for _, x := range upTo(0, 6) {
			_ = x
			list_cell := t.cellAt("screen", x, 0)
			_ = list_cell
			row := list_cell.row
			_ = row
			check(tt, row.hyperlink())
			cell := list_cell.cell
			_ = cell
			check(tt, cell.hyperlink())
			id := cell.linkID()
			_ = id
			equal(tt, id, 1)
		}
		// try testing.expect(t.isDirty(.{ .screen = .{ .x = 0, .y = 0 } }))
	}},
	{"print and end hyperlink", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{cols: 80, rows: 80, scrollback: 5000})
		t.gtLink("http://example.com", "")
		t.gtString("123")
		t.gtLink("", "")
		t.gtString("456")
		for _, x := range upTo(0, 3) {
			_ = x
			list_cell := t.cellAt("screen", x, 0)
			_ = list_cell
			row := list_cell.row
			_ = row
			check(tt, row.hyperlink())
			cell := list_cell.cell
			_ = cell
			check(tt, cell.hyperlink())
			id := cell.linkID()
			_ = id
			equal(tt, id, 1)
		}
		for _, x := range upTo(3, 6) {
			_ = x
			list_cell := t.cellAt("screen", x, 0)
			_ = list_cell
			row := list_cell.row
			_ = row
			check(tt, row.hyperlink())
			cell := list_cell.cell
			_ = cell
			check(tt, !cell.hyperlink())
		}
		// try testing.expect(t.isDirty(.{ .screen = .{ .x = 0, .y = 0 } }))
	}},
	{"print and change hyperlink", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{cols: 80, rows: 80, scrollback: 5000})
		t.gtLink("http://one.example.com", "")
		t.gtString("123")
		t.gtLink("http://two.example.com", "")
		t.gtString("456")
		for _, x := range upTo(0, 3) {
			_ = x
			list_cell := t.cellAt("screen", x, 0)
			_ = list_cell
			cell := list_cell.cell
			_ = cell
			check(tt, cell.hyperlink())
			id := cell.linkID()
			_ = id
			equal(tt, id, 1)
		}
		for _, x := range upTo(3, 6) {
			_ = x
			list_cell := t.cellAt("screen", x, 0)
			_ = list_cell
			cell := list_cell.cell
			_ = cell
			check(tt, cell.hyperlink())
			id := cell.linkID()
			_ = id
			equal(tt, id, 2)
		}
		// try testing.expect(t.isDirty(.{ .screen = .{ .x = 0, .y = 0 } }))
	}},
	{"overwrite hyperlink", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{cols: 80, rows: 80, scrollback: 5000})
		t.gtLink("http://one.example.com", "")
		t.gtString("123")
		t.setCursorPos(1, 1)
		t.gtLink("", "")
		t.gtString("456")
		for _, x := range upTo(0, 3) {
			_ = x
			list_cell := t.cellAt("screen", x, 0)
			_ = list_cell
			row := list_cell.row
			_ = row
			check(tt, !row.hyperlink())
			cell := list_cell.cell
			_ = cell
			check(tt, !cell.hyperlink())
			// try testing.expect(page.lookupHyperlink(cell) == null)
			// try testing.expectEqual(0, page.hyperlink_set.count())
		}
		// try testing.expect(t.isDirty(.{ .screen = .{ .x = 0, .y = 0 } }))
	}},
	{"print wide char at right edge with hyperlink", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{cols: 10, rows: 5, scrollback: 5000})
		t.gtLink("http://example.com", "")
		t.setCursorPos(1, 10)
		t.gtPrint(0x4E2D)
		equal(tt, t.scr.cur.y, 1)
		equal(tt, t.scr.cur.x, 2)
		{
			list_cell := t.cellAt("screen", 9, 0)
			_ = list_cell
			equal(tt, list_cell.cell.wide(), SpacerHead)
			check(tt, list_cell.cell.hyperlink())
			check(tt, list_cell.row.wrap())
		}
		{
			list_cell := t.cellAt("screen", 0, 1)
			_ = list_cell
			equal(tt, list_cell.cell.cp(), 0x4E2D)
			equal(tt, list_cell.cell.wide(), Wide)
			check(tt, list_cell.cell.hyperlink())
		}
		{
			list_cell := t.cellAt("screen", 1, 1)
			_ = list_cell
			equal(tt, list_cell.cell.wide(), SpacerTail)
			check(tt, list_cell.cell.hyperlink())
		}
	}},
	{"linefeed and carriage return", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{cols: 80, rows: 80, scrollback: 5000})
		for _, c := range "hello" {
			_ = c
			t.gtPrint(c)
		}
		// t.clearDirty()
		t.carriageReturn()
		// try testing.expect(!t.isDirty(.{ .screen = .{ .x = 0, .y = 0 } }))
		t.gtLineFeed()
		// try testing.expect(t.isDirty(.{ .screen = .{ .x = 0, .y = 0 } }))
		// try testing.expect(t.isDirty(.{ .screen = .{ .x = 0, .y = 1 } }))
		for _, c := range "world" {
			_ = c
			t.gtPrint(c)
		}
		equal(tt, t.scr.cur.y, 1)
		equal(tt, t.scr.cur.x, 5)
		{
			str := t.plain()
			equal(tt, str, "hello\nworld")
		}
	}},
	{"linefeed unsets pending wrap", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{cols: 5, rows: 80, scrollback: 5000})
		for _, c := range "hello" {
			_ = c
			t.gtPrint(c)
		}
		check(tt, t.scr.cur.pending == true)
		// t.clearDirty()
		t.gtLineFeed()
		// try testing.expect(t.isDirty(.{ .screen = .{ .x = 0, .y = 0 } }))
		// try testing.expect(t.isDirty(.{ .screen = .{ .x = 0, .y = 1 } }))
		check(tt, t.scr.cur.pending == false)
	}},
	{"linefeed mode automatic carriage return", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{cols: 10, rows: 10, scrollback: 5000})
		t.modes[modeNewLine] = true
		t.gtString("123456")
		t.gtLineFeed()
		t.gtPrint('X')
		{
			str := t.plain()
			equal(tt, str, "123456\nX")
		}
	}},
	{"carriage return unsets pending wrap", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{cols: 5, rows: 80, scrollback: 5000})
		for _, c := range "hello" {
			_ = c
			t.gtPrint(c)
		}
		check(tt, t.scr.cur.pending == true)
		t.carriageReturn()
		check(tt, t.scr.cur.pending == false)
	}},
	{"carriage return origin mode moves to left margin", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{cols: 5, rows: 80, scrollback: 5000})
		t.modes[modeOrigin] = true
		t.scr.cur.x = 0
		t.left = 2
		t.carriageReturn()
		equal(tt, t.scr.cur.x, 2)
	}},
	{"carriage return left of left margin moves to zero", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{cols: 5, rows: 80, scrollback: 5000})
		t.scr.cur.x = 1
		t.left = 2
		t.carriageReturn()
		equal(tt, t.scr.cur.x, 0)
	}},
	{"carriage return right of left margin moves to left margin", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{cols: 5, rows: 80, scrollback: 5000})
		t.scr.cur.x = 3
		t.left = 2
		t.carriageReturn()
		equal(tt, t.scr.cur.x, 2)
	}},
	{"backspace", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{cols: 80, rows: 80, scrollback: 5000})
		for _, c := range "hello" {
			_ = c
			t.gtPrint(c)
		}
		t.backspace()
		t.gtPrint('y')
		equal(tt, t.scr.cur.y, 0)
		equal(tt, t.scr.cur.x, 5)
		{
			str := t.plain()
			equal(tt, str, "helly")
		}
	}},
	{"horizontal tabs", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{cols: 20, rows: 5, scrollback: 5000})
		t.gtPrint('1')
		t.tab1()
		equal(tt, t.scr.cur.x, 8)
		t.tab1()
		equal(tt, t.scr.cur.x, 16)
		t.tab1()
		equal(tt, t.scr.cur.x, 19)
		t.tab1()
		equal(tt, t.scr.cur.x, 19)
	}},
	{"horizontal tabs starting on tabstop", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{cols: 20, rows: 5, scrollback: 5000})
		t.setCursorPos(t.scr.cur.y, 9)
		t.gtPrint('X')
		t.setCursorPos(t.scr.cur.y, 9)
		t.tab1()
		t.gtPrint('A')
		{
			str := t.plain()
			equal(tt, str, "        X       A")
		}
	}},
	{"horizontal tabs with right margin", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{cols: 20, rows: 5, scrollback: 5000})
		t.left = 2
		t.right = 5
		t.setCursorPos(t.scr.cur.y, 1)
		t.gtPrint('X')
		t.tab1()
		t.gtPrint('A')
		{
			str := t.plain()
			equal(tt, str, "X    A")
		}
	}},
	{"horizontal tabs back", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{cols: 20, rows: 5, scrollback: 5000})
		t.setCursorPos(t.scr.cur.y, 20)
		t.tabBack1()
		equal(tt, t.scr.cur.x, 16)
		t.tabBack1()
		equal(tt, t.scr.cur.x, 8)
		t.tabBack1()
		equal(tt, t.scr.cur.x, 0)
		t.tabBack1()
		equal(tt, t.scr.cur.x, 0)
	}},
	{"horizontal tabs back starting on tabstop", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{cols: 20, rows: 5, scrollback: 5000})
		t.setCursorPos(t.scr.cur.y, 9)
		t.gtPrint('X')
		t.setCursorPos(t.scr.cur.y, 9)
		t.tabBack1()
		t.gtPrint('A')
		{
			str := t.plain()
			equal(tt, str, "A       X")
		}
	}},
	{"horizontal tabs with left margin in origin mode", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{cols: 20, rows: 5, scrollback: 5000})
		t.modes[modeOrigin] = true
		t.left = 2
		t.right = 5
		t.setCursorPos(1, 2)
		t.gtPrint('X')
		t.tabBack1()
		t.gtPrint('A')
		{
			str := t.plain()
			equal(tt, str, "  AX")
		}
	}},
	{"horizontal tab back with cursor before left margin", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{cols: 20, rows: 5, scrollback: 5000})
		t.modes[modeOrigin] = true
		t.saveCursor()
		t.modes[modeMargins] = true
		t.gtSideMargins(5, 0)
		t.restoreCursor()
		t.tabBack1()
		t.gtPrint('X')
		{
			str := t.plain()
			equal(tt, str, "X")
		}
	}},
	{"cursorPos resets wrap", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{rows: 5, cols: 5, scrollback: 5000})
		for _, c := range "ABCDE" {
			_ = c
			t.gtPrint(c)
		}
		check(tt, t.scr.cur.pending)
		t.setCursorPos(1, 1)
		check(tt, !t.scr.cur.pending)
		t.gtPrint('X')
		{
			str := t.plain()
			equal(tt, str, "XBCDE")
		}
	}},
	{"cursorPos off the screen", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{rows: 5, cols: 5, scrollback: 5000})
		t.setCursorPos(500, 500)
		t.gtPrint('X')
		{
			str := t.plain()
			equal(tt, str, "\n\n\n\n    X")
		}
	}},
	{"cursorPos relative to origin", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{rows: 5, cols: 5, scrollback: 5000})
		t.top = 2
		t.bottom = 3
		t.modes[modeOrigin] = true
		t.setCursorPos(1, 1)
		t.gtPrint('X')
		{
			str := t.plain()
			equal(tt, str, "\n\nX")
		}
	}},
	{"cursorPos relative to origin with left/right", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{rows: 5, cols: 5, scrollback: 5000})
		t.top = 2
		t.bottom = 3
		t.left = 2
		t.right = 4
		t.modes[modeOrigin] = true
		t.setCursorPos(1, 1)
		t.gtPrint('X')
		{
			str := t.plain()
			equal(tt, str, "\n\n  X")
		}
	}},
	{"cursorPos limits with full scroll region", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{rows: 5, cols: 5, scrollback: 5000})
		t.top = 2
		t.bottom = 3
		t.left = 2
		t.right = 4
		t.modes[modeOrigin] = true
		t.setCursorPos(500, 500)
		t.gtPrint('X')
		{
			str := t.plain()
			equal(tt, str, "\n\n\n    X")
		}
	}},
	{"setCursorPos (original test)", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{cols: 80, rows: 80, scrollback: 5000})
		equal(tt, t.scr.cur.x, 0)
		equal(tt, t.scr.cur.y, 0)
		t.setCursorPos(0, 0)
		equal(tt, t.scr.cur.x, 0)
		equal(tt, t.scr.cur.y, 0)
		t.setCursorPos(81, 81)
		equal(tt, t.scr.cur.x, 79)
		equal(tt, t.scr.cur.y, 79)
		t.setCursorPos(0, 80)
		t.gtPrint('c')
		check(tt, t.scr.cur.pending)
		t.setCursorPos(0, 80)
		check(tt, !t.scr.cur.pending)
		t.modes[modeOrigin] = true
		t.setCursorPos(81, 81)
		equal(tt, t.scr.cur.x, 79)
		equal(tt, t.scr.cur.y, 79)
		t.gtMargins(10, t.rows)
		t.setCursorPos(0, 0)
		equal(tt, t.scr.cur.x, 0)
		equal(tt, t.scr.cur.y, 9)
		t.setCursorPos(1, 1)
		equal(tt, t.scr.cur.x, 0)
		equal(tt, t.scr.cur.y, 9)
		t.setCursorPos(100, 0)
		equal(tt, t.scr.cur.x, 0)
		equal(tt, t.scr.cur.y, 79)
		t.gtMargins(10, 11)
		t.setCursorPos(2, 0)
		equal(tt, t.scr.cur.x, 0)
		equal(tt, t.scr.cur.y, 10)
	}},
	{"setTopAndBottomMargin simple", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{rows: 5, cols: 5, scrollback: 5000})
		t.gtString("ABC")
		t.carriageReturn()
		t.gtLineFeed()
		t.gtString("DEF")
		t.carriageReturn()
		t.gtLineFeed()
		t.gtString("GHI")
		t.gtMargins(0, 0)
		// t.clearDirty()
		t.scrollDown(1)
		// try testing.expect(t.isDirty(.{ .active = .{ .x = 0, .y = 0 } }))
		// try testing.expect(t.isDirty(.{ .active = .{ .x = 0, .y = 1 } }))
		// try testing.expect(t.isDirty(.{ .active = .{ .x = 0, .y = 2 } }))
		// try testing.expect(t.isDirty(.{ .active = .{ .x = 0, .y = 3 } }))
		{
			str := t.plain()
			equal(tt, str, "\nABC\nDEF\nGHI")
		}
	}},
	{"setTopAndBottomMargin top only", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{rows: 5, cols: 5, scrollback: 5000})
		t.gtString("ABC")
		t.carriageReturn()
		t.gtLineFeed()
		t.gtString("DEF")
		t.carriageReturn()
		t.gtLineFeed()
		t.gtString("GHI")
		t.gtMargins(2, 0)
		// t.clearDirty()
		t.scrollDown(1)
		// try testing.expect(t.isDirty(.{ .active = .{ .x = 0, .y = 0 } }))
		// try testing.expect(t.isDirty(.{ .active = .{ .x = 0, .y = 1 } }))
		// try testing.expect(t.isDirty(.{ .active = .{ .x = 0, .y = 2 } }))
		// try testing.expect(t.isDirty(.{ .active = .{ .x = 0, .y = 3 } }))
		{
			str := t.plain()
			equal(tt, str, "ABC\n\nDEF\nGHI")
		}
	}},
	{"setTopAndBottomMargin top and bottom", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{rows: 5, cols: 5, scrollback: 5000})
		t.gtString("ABC")
		t.carriageReturn()
		t.gtLineFeed()
		t.gtString("DEF")
		t.carriageReturn()
		t.gtLineFeed()
		t.gtString("GHI")
		t.gtMargins(1, 2)
		// t.clearDirty()
		t.scrollDown(1)
		// try testing.expect(t.isDirty(.{ .active = .{ .x = 0, .y = 0 } }))
		// try testing.expect(t.isDirty(.{ .active = .{ .x = 0, .y = 1 } }))
		// try testing.expect(!t.isDirty(.{ .active = .{ .x = 0, .y = 2 } }))
		{
			str := t.plain()
			equal(tt, str, "\nABC\nGHI")
		}
	}},
	{"setTopAndBottomMargin top equal to bottom", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{rows: 5, cols: 5, scrollback: 5000})
		t.gtString("ABC")
		t.carriageReturn()
		t.gtLineFeed()
		t.gtString("DEF")
		t.carriageReturn()
		t.gtLineFeed()
		t.gtString("GHI")
		t.gtMargins(2, 2)
		// t.clearDirty()
		t.scrollDown(1)
		// try testing.expect(t.isDirty(.{ .active = .{ .x = 0, .y = 0 } }))
		// try testing.expect(t.isDirty(.{ .active = .{ .x = 0, .y = 1 } }))
		// try testing.expect(t.isDirty(.{ .active = .{ .x = 0, .y = 2 } }))
		// try testing.expect(t.isDirty(.{ .active = .{ .x = 0, .y = 3 } }))
		{
			str := t.plain()
			equal(tt, str, "\nABC\nDEF\nGHI")
		}
	}},
	{"setLeftAndRightMargin simple", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{rows: 5, cols: 5, scrollback: 5000})
		t.gtString("ABC")
		t.carriageReturn()
		t.gtLineFeed()
		t.gtString("DEF")
		t.carriageReturn()
		t.gtLineFeed()
		t.gtString("GHI")
		t.modes[modeMargins] = true
		t.gtSideMargins(0, 0)
		// t.clearDirty()
		t.eraseChars1(1)
		// try testing.expect(t.isDirty(.{ .active = .{ .x = 0, .y = 0 } }))
		// try testing.expect(!t.isDirty(.{ .active = .{ .x = 0, .y = 1 } }))
		{
			str := t.plain()
			equal(tt, str, " BC\nDEF\nGHI")
		}
	}},
	{"setLeftAndRightMargin left only", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{rows: 5, cols: 5, scrollback: 5000})
		t.gtString("ABC")
		t.carriageReturn()
		t.gtLineFeed()
		t.gtString("DEF")
		t.carriageReturn()
		t.gtLineFeed()
		t.gtString("GHI")
		t.modes[modeMargins] = true
		t.gtSideMargins(2, 0)
		equal(tt, t.left, 1)
		equal(tt, t.right, t.cols-1)
		t.setCursorPos(1, 2)
		// t.clearDirty()
		t.insertLines(1)
		// try testing.expect(t.isDirty(.{ .active = .{ .x = 0, .y = 0 } }))
		// try testing.expect(t.isDirty(.{ .active = .{ .x = 0, .y = 1 } }))
		// try testing.expect(t.isDirty(.{ .active = .{ .x = 0, .y = 2 } }))
		// try testing.expect(t.isDirty(.{ .active = .{ .x = 0, .y = 3 } }))
		{
			str := t.plain()
			equal(tt, str, "A\nDBC\nGEF\n HI")
		}
	}},
	{"setLeftAndRightMargin left and right", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{rows: 5, cols: 5, scrollback: 5000})
		t.gtString("ABC")
		t.carriageReturn()
		t.gtLineFeed()
		t.gtString("DEF")
		t.carriageReturn()
		t.gtLineFeed()
		t.gtString("GHI")
		t.modes[modeMargins] = true
		t.gtSideMargins(1, 2)
		t.setCursorPos(1, 2)
		// t.clearDirty()
		t.insertLines(1)
		// try testing.expect(t.isDirty(.{ .active = .{ .x = 0, .y = 0 } }))
		// try testing.expect(t.isDirty(.{ .active = .{ .x = 0, .y = 1 } }))
		// try testing.expect(t.isDirty(.{ .active = .{ .x = 0, .y = 2 } }))
		// try testing.expect(t.isDirty(.{ .active = .{ .x = 0, .y = 3 } }))
		{
			str := t.plain()
			equal(tt, str, "  C\nABF\nDEI\nGH")
		}
	}},
	{"setLeftAndRightMargin left equal right", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{rows: 5, cols: 5, scrollback: 5000})
		t.gtString("ABC")
		t.carriageReturn()
		t.gtLineFeed()
		t.gtString("DEF")
		t.carriageReturn()
		t.gtLineFeed()
		t.gtString("GHI")
		t.modes[modeMargins] = true
		t.gtSideMargins(2, 2)
		t.setCursorPos(1, 2)
		// t.clearDirty()
		t.insertLines(1)
		// try testing.expect(t.isDirty(.{ .active = .{ .x = 0, .y = 0 } }))
		// try testing.expect(t.isDirty(.{ .active = .{ .x = 0, .y = 1 } }))
		// try testing.expect(t.isDirty(.{ .active = .{ .x = 0, .y = 2 } }))
		// try testing.expect(t.isDirty(.{ .active = .{ .x = 0, .y = 3 } }))
		{
			str := t.plain()
			equal(tt, str, "\nABC\nDEF\nGHI")
		}
	}},
	{"setLeftAndRightMargin mode 69 unset", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{rows: 5, cols: 5, scrollback: 5000})
		t.gtString("ABC")
		t.carriageReturn()
		t.gtLineFeed()
		t.gtString("DEF")
		t.carriageReturn()
		t.gtLineFeed()
		t.gtString("GHI")
		t.modes[modeMargins] = false
		t.gtSideMargins(1, 2)
		t.setCursorPos(1, 2)
		// t.clearDirty()
		t.insertLines(1)
		// try testing.expect(t.isDirty(.{ .active = .{ .x = 0, .y = 0 } }))
		// try testing.expect(t.isDirty(.{ .active = .{ .x = 0, .y = 1 } }))
		// try testing.expect(t.isDirty(.{ .active = .{ .x = 0, .y = 2 } }))
		// try testing.expect(t.isDirty(.{ .active = .{ .x = 0, .y = 3 } }))
		{
			str := t.plain()
			equal(tt, str, "\nABC\nDEF\nGHI")
		}
	}},
	{"insertLines colors with bg color", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{rows: 5, cols: 5, scrollback: 5000})
		t.gtString("ABC")
		t.carriageReturn()
		t.gtLineFeed()
		t.gtString("DEF")
		t.carriageReturn()
		t.gtLineFeed()
		t.gtString("GHI")
		t.setCursorPos(2, 2)
		t.Write([]byte("\x1b[48;2;255;0;0m"))
		t.insertLines(1)
		{
			str := t.plain()
			equal(tt, str, "ABC\n\nDEF\nGHI")
		}
		for _, x := range upTo(0, t.cols) {
			_ = x
			list_cell := t.cellAt("active", x, 1)
			_ = list_cell
			check(tt, list_cell.cell.bgOnly())
			equal(tt, list_cell.cell.bgRGB(), RGB{0xFF, 0, 0})
		}
	}},
	{"insertLines handles style refs", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{cols: 5, rows: 3, scrollback: 5000})
		t.gtString("ABC")
		t.carriageReturn()
		t.gtLineFeed()
		t.gtString("DEF")
		t.carriageReturn()
		t.gtLineFeed()
		t.Write([]byte("\x1b[1m"))
		t.gtString("GHI")
		t.Write([]byte("\x1b[0m"))
		// try testing.expectEqual(@as(usize, 1), page.styles.count())
		t.setCursorPos(2, 2)
		t.insertLines(1)
		{
			str := t.plain()
			equal(tt, str, "ABC\n\nDEF")
		}
		// try testing.expectEqual(@as(usize, 0), page.styles.count())
	}},
	{"insertLines outside of scroll region", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{rows: 5, cols: 5, scrollback: 5000})
		t.gtString("ABC")
		t.carriageReturn()
		t.gtLineFeed()
		t.gtString("DEF")
		t.carriageReturn()
		t.gtLineFeed()
		t.gtString("GHI")
		t.gtMargins(3, 4)
		t.setCursorPos(2, 2)
		// t.clearDirty()
		t.insertLines(1)
		// try testing.expect(!t.isDirty(.{ .active = .{ .x = 0, .y = 0 } }))
		// try testing.expect(!t.isDirty(.{ .active = .{ .x = 0, .y = 1 } }))
		// try testing.expect(!t.isDirty(.{ .active = .{ .x = 0, .y = 2 } }))
		{
			str := t.plain()
			equal(tt, str, "ABC\nDEF\nGHI")
		}
	}},
	{"insertLines top/bottom scroll region", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{rows: 5, cols: 5, scrollback: 5000})
		t.gtString("ABC")
		t.carriageReturn()
		t.gtLineFeed()
		t.gtString("DEF")
		t.carriageReturn()
		t.gtLineFeed()
		t.gtString("GHI")
		t.carriageReturn()
		t.gtLineFeed()
		t.gtString("123")
		t.gtMargins(1, 3)
		t.setCursorPos(2, 2)
		// t.clearDirty()
		t.insertLines(1)
		// try testing.expect(!t.isDirty(.{ .active = .{ .x = 0, .y = 0 } }))
		// try testing.expect(t.isDirty(.{ .active = .{ .x = 0, .y = 1 } }))
		// try testing.expect(t.isDirty(.{ .active = .{ .x = 0, .y = 2 } }))
		// try testing.expect(!t.isDirty(.{ .active = .{ .x = 0, .y = 3 } }))
		{
			str := t.plain()
			equal(tt, str, "ABC\n\nDEF\n123")
		}
	}},
	{"insertLines (legacy test)", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{cols: 2, rows: 5, scrollback: 5000})
		t.gtPrint('A')
		t.carriageReturn()
		t.gtLineFeed()
		t.gtPrint('B')
		t.carriageReturn()
		t.gtLineFeed()
		t.gtPrint('C')
		t.carriageReturn()
		t.gtLineFeed()
		t.gtPrint('D')
		t.carriageReturn()
		t.gtLineFeed()
		t.gtPrint('E')
		t.setCursorPos(2, 1)
		t.insertLines(2)
		{
			str := t.plain()
			equal(tt, str, "A\n\n\nB\nC")
		}
	}},
	{"insertLines with scroll region", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{cols: 2, rows: 6, scrollback: 5000})
		t.gtPrint('A')
		t.carriageReturn()
		t.gtLineFeed()
		t.gtPrint('B')
		t.carriageReturn()
		t.gtLineFeed()
		t.gtPrint('C')
		t.carriageReturn()
		t.gtLineFeed()
		t.gtPrint('D')
		t.carriageReturn()
		t.gtLineFeed()
		t.gtPrint('E')
		t.gtMargins(1, 2)
		t.setCursorPos(1, 1)
		// t.clearDirty()
		t.insertLines(1)
		// try testing.expect(t.isDirty(.{ .active = .{ .x = 0, .y = 0 } }))
		// try testing.expect(t.isDirty(.{ .active = .{ .x = 0, .y = 1 } }))
		// try testing.expect(!t.isDirty(.{ .active = .{ .x = 0, .y = 2 } }))
		t.gtPrint('X')
		{
			str := t.plain()
			equal(tt, str, "X\nA\nC\nD\nE")
		}
	}},
	{"insertLines more than remaining", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{cols: 2, rows: 5, scrollback: 5000})
		t.gtPrint('A')
		t.carriageReturn()
		t.gtLineFeed()
		t.gtPrint('B')
		t.carriageReturn()
		t.gtLineFeed()
		t.gtPrint('C')
		t.carriageReturn()
		t.gtLineFeed()
		t.gtPrint('D')
		t.carriageReturn()
		t.gtLineFeed()
		t.gtPrint('E')
		t.setCursorPos(2, 1)
		// t.clearDirty()
		t.insertLines(20)
		// try testing.expect(!t.isDirty(.{ .active = .{ .x = 0, .y = 0 } }))
		// try testing.expect(t.isDirty(.{ .active = .{ .x = 0, .y = 1 } }))
		// try testing.expect(t.isDirty(.{ .active = .{ .x = 0, .y = 2 } }))
		{
			str := t.plain()
			equal(tt, str, "A")
		}
	}},
	{"insertLines resets pending wrap", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{rows: 5, cols: 5, scrollback: 5000})
		for _, c := range "ABCDE" {
			_ = c
			t.gtPrint(c)
		}
		check(tt, t.scr.cur.pending)
		t.insertLines(1)
		check(tt, !t.scr.cur.pending)
		t.gtPrint('B')
		{
			str := t.plain()
			equal(tt, str, "B\nABCDE")
		}
	}},
	{"insertLines resets wrap", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{rows: 3, cols: 3, scrollback: 5000})
		t.gtPrint('1')
		t.carriageReturn()
		t.gtLineFeed()
		for _, c := range "ABCDEF" {
			_ = c
			t.gtPrint(c)
		}
		t.setCursorPos(1, 1)
		t.insertLines(1)
		t.gtPrint('X')
		{
			str := t.plain()
			equal(tt, str, "X\n1\nABC")
		}
		{
			list_cell := t.cellAt("active", 0, 2)
			_ = list_cell
			row := list_cell.row
			_ = row
			check(tt, !row.wrap())
		}
	}},
	{"insertLines multi-codepoint graphemes", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{rows: 5, cols: 5, scrollback: 5000})
		t.modes[modeGraphemes] = true
		t.gtString("ABC")
		t.carriageReturn()
		t.gtLineFeed()
		t.gtPrint(0x1F468)
		t.gtPrint(0x200D)
		t.gtPrint(0x1F469)
		t.gtPrint(0x200D)
		t.gtPrint(0x1F467)
		t.carriageReturn()
		t.gtLineFeed()
		t.gtString("GHI")
		t.setCursorPos(2, 2)
		t.insertLines(1)
		{
			str := t.plain()
			equal(tt, str, "ABC\n\n👨‍👩‍👧\nGHI")
		}
	}},
	{"insertLines left/right scroll region", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{cols: 10, rows: 10, scrollback: 5000})
		t.gtString("ABC123")
		t.carriageReturn()
		t.gtLineFeed()
		t.gtString("DEF456")
		t.carriageReturn()
		t.gtLineFeed()
		t.gtString("GHI789")
		t.left = 1
		t.right = 3
		t.setCursorPos(2, 2)
		// t.clearDirty()
		t.insertLines(1)
		// try testing.expect(!t.isDirty(.{ .active = .{ .x = 0, .y = 0 } }))
		// try testing.expect(t.isDirty(.{ .active = .{ .x = 0, .y = 1 } }))
		// try testing.expect(t.isDirty(.{ .active = .{ .x = 0, .y = 2 } }))
		// try testing.expect(t.isDirty(.{ .active = .{ .x = 0, .y = 3 } }))
		{
			str := t.plain()
			equal(tt, str, "ABC123\nD   56\nGEF489\n HI7")
		}
	}},
	{"scrollUp moves hyperlink", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{rows: 5, cols: 5, scrollback: 5000})
		t.gtString("ABC")
		t.carriageReturn()
		t.gtLineFeed()
		t.gtLink("http://example.com", "")
		t.gtString("DEF")
		t.gtLink("", "")
		t.carriageReturn()
		t.gtLineFeed()
		t.gtString("GHI")
		t.setCursorPos(2, 2)
		t.scrollUp(1)
		{
			str := t.plain()
			equal(tt, str, "DEF\nGHI")
		}
		for _, x := range upTo(0, 3) {
			_ = x
			list_cell := t.cellAt("viewport", x, 0)
			_ = list_cell
			row := list_cell.row
			_ = row
			check(tt, row.hyperlink())
			cell := list_cell.cell
			_ = cell
			check(tt, cell.hyperlink())
			id := cell.linkID()
			_ = id
			equal(tt, id, 1)
			// try testing.expectEqual(1, page.hyperlink_set.count())
		}
		for _, x := range upTo(0, 3) {
			_ = x
			list_cell := t.cellAt("viewport", x, 1)
			_ = list_cell
			row := list_cell.row
			_ = row
			check(tt, !row.hyperlink())
			cell := list_cell.cell
			_ = cell
			check(tt, !cell.hyperlink())
			id := cell.linkID()
			_ = id
			check(tt, id == 0)
		}
	}},
	{"scrollUp clears hyperlink", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{rows: 5, cols: 5, scrollback: 5000})
		t.gtLink("http://example.com", "")
		t.gtString("ABC")
		t.gtLink("", "")
		t.carriageReturn()
		t.gtLineFeed()
		t.gtString("DEF")
		t.carriageReturn()
		t.gtLineFeed()
		t.gtString("GHI")
		t.setCursorPos(2, 2)
		t.scrollUp(1)
		{
			str := t.plain()
			equal(tt, str, "DEF\nGHI")
		}
		for _, x := range upTo(0, 3) {
			_ = x
			list_cell := t.cellAt("viewport", x, 0)
			_ = list_cell
			row := list_cell.row
			_ = row
			check(tt, !row.hyperlink())
			cell := list_cell.cell
			_ = cell
			check(tt, !cell.hyperlink())
			id := cell.linkID()
			_ = id
			check(tt, id == 0)
		}
	}},
	{"scrollUp top/bottom scroll region", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{rows: 5, cols: 5, scrollback: 5000})
		t.gtString("ABC")
		t.carriageReturn()
		t.gtLineFeed()
		t.gtString("DEF")
		t.carriageReturn()
		t.gtLineFeed()
		t.gtString("GHI")
		t.gtMargins(2, 3)
		t.setCursorPos(1, 1)
		// t.clearDirty()
		t.scrollUp(1)
		// try testing.expect(t.isDirty(.{ .active = .{ .x = 0, .y = 0 } }))
		// try testing.expect(t.isDirty(.{ .active = .{ .x = 0, .y = 1 } }))
		// try testing.expect(t.isDirty(.{ .active = .{ .x = 0, .y = 2 } }))
		{
			str := t.plain()
			equal(tt, str, "ABC\nGHI")
		}
	}},
	{"scrollUp left/right scroll region", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{cols: 10, rows: 10, scrollback: 5000})
		t.gtString("ABC123")
		t.carriageReturn()
		t.gtLineFeed()
		t.gtString("DEF456")
		t.carriageReturn()
		t.gtLineFeed()
		t.gtString("GHI789")
		t.left = 1
		t.right = 3
		t.setCursorPos(2, 2)
		cursor := t.scr.cur
		_ = cursor
		// t.clearDirty()
		t.scrollUp(1)
		equal(tt, t.scr.cur.x, cursor.x)
		equal(tt, t.scr.cur.y, cursor.y)
		// try testing.expect(t.isDirty(.{ .active = .{ .x = 0, .y = 0 } }))
		// try testing.expect(t.isDirty(.{ .active = .{ .x = 0, .y = 1 } }))
		// try testing.expect(t.isDirty(.{ .active = .{ .x = 0, .y = 2 } }))
		{
			str := t.plain()
			equal(tt, str, "AEF423\nDHI756\nG   89")
		}
	}},
	{"scrollUp left/right scroll region hyperlink", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{cols: 10, rows: 10, scrollback: 5000})
		t.gtString("ABC123")
		t.carriageReturn()
		t.gtLineFeed()
		t.gtLink("http://example.com", "")
		t.gtString("DEF456")
		t.gtLink("", "")
		t.carriageReturn()
		t.gtLineFeed()
		t.gtString("GHI789")
		t.left = 1
		t.right = 3
		t.setCursorPos(2, 2)
		t.scrollUp(1)
		{
			str := t.plain()
			equal(tt, str, "AEF423\nDHI756\nG   89")
		}
		{
			for _, x := range upTo(0, 1) {
				_ = x
				list_cell := t.cellAt("viewport", x, 0)
				_ = list_cell
				cell := list_cell.cell
				_ = cell
				check(tt, !cell.hyperlink())
				id := cell.linkID()
				_ = id
				check(tt, id == 0)
			}
			for _, x := range upTo(1, 4) {
				_ = x
				list_cell := t.cellAt("viewport", x, 0)
				_ = list_cell
				row := list_cell.row
				_ = row
				check(tt, row.hyperlink())
				cell := list_cell.cell
				_ = cell
				check(tt, cell.hyperlink())
				id := cell.linkID()
				_ = id
				equal(tt, id, 1)
				// try testing.expectEqual(1, page.hyperlink_set.count())
			}
			for _, x := range upTo(4, 6) {
				_ = x
				list_cell := t.cellAt("viewport", x, 0)
				_ = list_cell
				cell := list_cell.cell
				_ = cell
				check(tt, !cell.hyperlink())
				id := cell.linkID()
				_ = id
				check(tt, id == 0)
			}
		}
		{
			for _, x := range upTo(0, 1) {
				_ = x
				list_cell := t.cellAt("viewport", x, 1)
				_ = list_cell
				row := list_cell.row
				_ = row
				check(tt, row.hyperlink())
				cell := list_cell.cell
				_ = cell
				check(tt, cell.hyperlink())
				id := cell.linkID()
				_ = id
				equal(tt, id, 1)
				// try testing.expectEqual(1, page.hyperlink_set.count())
			}
			for _, x := range upTo(1, 4) {
				_ = x
				list_cell := t.cellAt("viewport", x, 1)
				_ = list_cell
				cell := list_cell.cell
				_ = cell
				check(tt, !cell.hyperlink())
				id := cell.linkID()
				_ = id
				check(tt, id == 0)
			}
			for _, x := range upTo(4, 6) {
				_ = x
				list_cell := t.cellAt("viewport", x, 1)
				_ = list_cell
				row := list_cell.row
				_ = row
				check(tt, row.hyperlink())
				cell := list_cell.cell
				_ = cell
				check(tt, cell.hyperlink())
				id := cell.linkID()
				_ = id
				equal(tt, id, 1)
				// try testing.expectEqual(1, page.hyperlink_set.count())
			}
		}
	}},
	{"scrollUp preserves pending wrap", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{rows: 5, cols: 5, scrollback: 5000})
		t.setCursorPos(1, 5)
		t.gtPrint('A')
		t.setCursorPos(2, 5)
		t.gtPrint('B')
		t.setCursorPos(3, 5)
		t.gtPrint('C')
		t.scrollUp(1)
		t.gtPrint('X')
		{
			str := t.plain()
			equal(tt, str, "    B\n    C\n\nX")
		}
	}},
	{"scrollUp full top/bottom region", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{rows: 5, cols: 5, scrollback: 5000})
		t.gtString("top")
		t.setCursorPos(5, 1)
		t.gtString("ABCDE")
		t.gtMargins(2, 5)
		// t.clearDirty()
		t.scrollUp(4)
		// try testing.expect(t.isDirty(.{ .active = .{ .x = 0, .y = 0 } }))
		// try testing.expect(t.isDirty(.{ .active = .{ .x = 0, .y = 1 } }))
		{
			str := t.plain()
			equal(tt, str, "top")
		}
	}},
	{"scrollUp full top/bottomleft/right scroll region", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{rows: 5, cols: 5, scrollback: 5000})
		t.gtString("top")
		t.setCursorPos(5, 1)
		t.gtString("ABCDE")
		t.modes[modeMargins] = true
		t.gtMargins(2, 5)
		t.gtSideMargins(2, 4)
		// t.clearDirty()
		t.scrollUp(4)
		// try testing.expect(t.isDirty(.{ .active = .{ .x = 0, .y = 0 } }))
		for _, y := range upTo(1, 5) {
			_ = y
			// try testing.expect(t.isDirty(.{ .active = .{ .x = 0, .y = @intCast(y), } }))
		}
		{
			str := t.plain()
			equal(tt, str, "top\n\n\n\nA   E")
		}
	}},
	{"scrollUp creates scrollback in primary screen", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{rows: 5, cols: 5, scrollback: 5000})
		t.gtString("AAAAA")
		t.carriageReturn()
		t.gtLineFeed()
		t.gtString("BBBBB")
		t.carriageReturn()
		t.gtLineFeed()
		t.gtString("CCCCC")
		t.carriageReturn()
		t.gtLineFeed()
		t.gtString("DDDDD")
		t.carriageReturn()
		t.gtLineFeed()
		t.gtString("EEEEE")
		// t.clearDirty()
		t.scrollUp(1)
		// try testing.expect(t.screens.active.cursor.page_row.dirty)
		{
			str := t.plain()
			equal(tt, str, "BBBBB\nCCCCC\nDDDDD\nEEEEE")
		}
		t.scrollTop()
		{
			str := t.plain()
			equal(tt, str, "AAAAA\nBBBBB\nCCCCC\nDDDDD\nEEEEE")
		}
	}},
	{"scrollUp with max_scrollback_bytes zero", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{rows: 5, cols: 5, scrollback: 0})
		t.gtString("AAAAA")
		t.carriageReturn()
		t.gtLineFeed()
		t.gtString("BBBBB")
		t.carriageReturn()
		t.gtLineFeed()
		t.gtString("CCCCC")
		t.scrollUp(1)
		{
			str := t.plain()
			equal(tt, str, "BBBBB\nCCCCC")
		}
		t.scrollTop()
		{
			str := t.plain()
			equal(tt, str, "BBBBB\nCCCCC")
		}
	}},
	{"scrollUp with max_scrollback_bytes zero and top margin", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{rows: 5, cols: 5, scrollback: 0})
		t.gtString("AAAAA")
		t.carriageReturn()
		t.gtLineFeed()
		t.gtString("BBBBB")
		t.carriageReturn()
		t.gtLineFeed()
		t.gtString("CCCCC")
		t.carriageReturn()
		t.gtLineFeed()
		t.gtString("DDDDD")
		t.gtMargins(2, 5)
		t.scrollUp(1)
		{
			str := t.plain()
			equal(tt, str, "AAAAA\nCCCCC\nDDDDD")
		}
	}},
	{"scrollUp with max_scrollback_bytes zero and left/right margin", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{rows: 5, cols: 10, scrollback: 0})
		t.gtString("AAAAABBBBB")
		t.carriageReturn()
		t.gtLineFeed()
		t.gtString("CCCCCDDDDD")
		t.carriageReturn()
		t.gtLineFeed()
		t.gtString("EEEEEFFFFF")
		t.modes[modeMargins] = true
		t.gtSideMargins(2, 6)
		t.scrollUp(1)
		{
			str := t.plain()
			equal(tt, str, "ACCCCDBBBB\nCEEEEFDDDD\nE     FFFF")
		}
	}},
	{"scrollDown simple", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{rows: 5, cols: 5, scrollback: 5000})
		t.gtString("ABC")
		t.carriageReturn()
		t.gtLineFeed()
		t.gtString("DEF")
		t.carriageReturn()
		t.gtLineFeed()
		t.gtString("GHI")
		t.setCursorPos(2, 2)
		cursor := t.scr.cur
		_ = cursor
		// t.clearDirty()
		t.scrollDown(1)
		equal(tt, t.scr.cur.x, cursor.x)
		equal(tt, t.scr.cur.y, cursor.y)
		for _, y := range upTo(0, 5) {
			_ = y
			// try testing.expect(t.isDirty(.{ .active = .{ .x = 0, .y = @intCast(y), } }))
		}
		{
			str := t.plain()
			equal(tt, str, "\nABC\nDEF\nGHI")
		}
	}},
	{"scrollDown hyperlink moves", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{rows: 5, cols: 5, scrollback: 5000})
		t.gtLink("http://example.com", "")
		t.gtString("ABC")
		t.gtLink("", "")
		t.carriageReturn()
		t.gtLineFeed()
		t.gtString("DEF")
		t.carriageReturn()
		t.gtLineFeed()
		t.gtString("GHI")
		t.setCursorPos(2, 2)
		t.scrollDown(1)
		{
			str := t.plain()
			equal(tt, str, "\nABC\nDEF\nGHI")
		}
		for _, x := range upTo(0, 3) {
			_ = x
			list_cell := t.cellAt("viewport", x, 1)
			_ = list_cell
			row := list_cell.row
			_ = row
			check(tt, row.hyperlink())
			cell := list_cell.cell
			_ = cell
			check(tt, cell.hyperlink())
			id := cell.linkID()
			_ = id
			equal(tt, id, 1)
			// try testing.expectEqual(1, page.hyperlink_set.count())
		}
		for _, x := range upTo(0, 3) {
			_ = x
			list_cell := t.cellAt("viewport", x, 0)
			_ = list_cell
			row := list_cell.row
			_ = row
			check(tt, !row.hyperlink())
			cell := list_cell.cell
			_ = cell
			check(tt, !cell.hyperlink())
			id := cell.linkID()
			_ = id
			check(tt, id == 0)
		}
	}},
	{"scrollDown outside of scroll region", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{rows: 5, cols: 5, scrollback: 5000})
		t.gtString("ABC")
		t.carriageReturn()
		t.gtLineFeed()
		t.gtString("DEF")
		t.carriageReturn()
		t.gtLineFeed()
		t.gtString("GHI")
		t.gtMargins(3, 4)
		t.setCursorPos(2, 2)
		cursor := t.scr.cur
		_ = cursor
		// t.clearDirty()
		t.scrollDown(1)
		equal(tt, t.scr.cur.x, cursor.x)
		equal(tt, t.scr.cur.y, cursor.y)
		// try testing.expect(!t.isDirty(.{ .active = .{ .x = 0, .y = 0 } }))
		// try testing.expect(t.isDirty(.{ .active = .{ .x = 0, .y = 1 } }))
		// try testing.expect(t.isDirty(.{ .active = .{ .x = 0, .y = 2 } }))
		// try testing.expect(t.isDirty(.{ .active = .{ .x = 0, .y = 3 } }))
		{
			str := t.plain()
			equal(tt, str, "ABC\nDEF\n\nGHI")
		}
	}},
	{"scrollDown left/right scroll region", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{cols: 10, rows: 10, scrollback: 5000})
		t.gtString("ABC123")
		t.carriageReturn()
		t.gtLineFeed()
		t.gtString("DEF456")
		t.carriageReturn()
		t.gtLineFeed()
		t.gtString("GHI789")
		t.left = 1
		t.right = 3
		t.setCursorPos(2, 2)
		cursor := t.scr.cur
		_ = cursor
		// t.clearDirty()
		t.scrollDown(1)
		equal(tt, t.scr.cur.x, cursor.x)
		equal(tt, t.scr.cur.y, cursor.y)
		for _, y := range upTo(0, 4) {
			_ = y
			// try testing.expect(t.isDirty(.{ .active = .{ .x = 0, .y = @intCast(y), } }))
		}
		{
			str := t.plain()
			equal(tt, str, "A   23\nDBC156\nGEF489\n HI7")
		}
	}},
	{"scrollDown left/right scroll region hyperlink", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{cols: 10, rows: 10, scrollback: 5000})
		t.gtLink("http://example.com", "")
		t.gtString("ABC123")
		t.gtLink("", "")
		t.carriageReturn()
		t.gtLineFeed()
		t.gtString("DEF456")
		t.carriageReturn()
		t.gtLineFeed()
		t.gtString("GHI789")
		t.left = 1
		t.right = 3
		t.setCursorPos(2, 2)
		t.scrollDown(1)
		{
			str := t.plain()
			equal(tt, str, "A   23\nDBC156\nGEF489\n HI7")
		}
		{
			for _, x := range upTo(0, 1) {
				_ = x
				list_cell := t.cellAt("viewport", x, 0)
				_ = list_cell
				row := list_cell.row
				_ = row
				check(tt, row.hyperlink())
				cell := list_cell.cell
				_ = cell
				check(tt, cell.hyperlink())
				id := cell.linkID()
				_ = id
				equal(tt, id, 1)
				// try testing.expectEqual(1, page.hyperlink_set.count())
			}
			for _, x := range upTo(1, 4) {
				_ = x
				list_cell := t.cellAt("viewport", x, 0)
				_ = list_cell
				cell := list_cell.cell
				_ = cell
				check(tt, !cell.hyperlink())
				id := cell.linkID()
				_ = id
				check(tt, id == 0)
			}
			for _, x := range upTo(4, 6) {
				_ = x
				list_cell := t.cellAt("viewport", x, 0)
				_ = list_cell
				row := list_cell.row
				_ = row
				check(tt, row.hyperlink())
				cell := list_cell.cell
				_ = cell
				check(tt, cell.hyperlink())
				id := cell.linkID()
				_ = id
				equal(tt, id, 1)
				// try testing.expectEqual(1, page.hyperlink_set.count())
			}
		}
		{
			for _, x := range upTo(0, 1) {
				_ = x
				list_cell := t.cellAt("viewport", x, 1)
				_ = list_cell
				cell := list_cell.cell
				_ = cell
				check(tt, !cell.hyperlink())
				id := cell.linkID()
				_ = id
				check(tt, id == 0)
			}
			for _, x := range upTo(1, 4) {
				_ = x
				list_cell := t.cellAt("viewport", x, 1)
				_ = list_cell
				row := list_cell.row
				_ = row
				check(tt, row.hyperlink())
				cell := list_cell.cell
				_ = cell
				check(tt, cell.hyperlink())
				id := cell.linkID()
				_ = id
				equal(tt, id, 1)
				// try testing.expectEqual(1, page.hyperlink_set.count())
			}
			for _, x := range upTo(4, 6) {
				_ = x
				list_cell := t.cellAt("viewport", x, 1)
				_ = list_cell
				cell := list_cell.cell
				_ = cell
				check(tt, !cell.hyperlink())
				id := cell.linkID()
				_ = id
				check(tt, id == 0)
			}
		}
	}},
	{"scrollDown outside of left/right scroll region", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{cols: 10, rows: 10, scrollback: 5000})
		t.gtString("ABC123")
		t.carriageReturn()
		t.gtLineFeed()
		t.gtString("DEF456")
		t.carriageReturn()
		t.gtLineFeed()
		t.gtString("GHI789")
		t.left = 1
		t.right = 3
		t.setCursorPos(1, 1)
		cursor := t.scr.cur
		_ = cursor
		// t.clearDirty()
		t.scrollDown(1)
		equal(tt, t.scr.cur.x, cursor.x)
		equal(tt, t.scr.cur.y, cursor.y)
		for _, y := range upTo(0, 4) {
			_ = y
			// try testing.expect(t.isDirty(.{ .active = .{ .x = 0, .y = @intCast(y), } }))
		}
		{
			str := t.plain()
			equal(tt, str, "A   23\nDBC156\nGEF489\n HI7")
		}
	}},
	{"scrollDown preserves pending wrap", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{cols: 5, rows: 10, scrollback: 5000})
		t.setCursorPos(1, 5)
		t.gtPrint('A')
		t.setCursorPos(2, 5)
		t.gtPrint('B')
		t.setCursorPos(3, 5)
		t.gtPrint('C')
		t.scrollDown(1)
		t.gtPrint('X')
		{
			str := t.plain()
			equal(tt, str, "\n    A\n    B\nX   C")
		}
	}},
	{"eraseChars simple operation", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{rows: 5, cols: 5, scrollback: 5000})
		for _, c := range "ABC" {
			_ = c
			t.gtPrint(c)
		}
		t.setCursorPos(1, 1)
		// t.clearDirty()
		t.eraseChars1(2)
		t.gtPrint('X')
		// try testing.expect(t.isDirty(.{ .active = .{ .x = 0, .y = 0 } }))
		// try testing.expect(!t.isDirty(.{ .active = .{ .x = 0, .y = 1 } }))
		{
			str := t.plain()
			equal(tt, str, "X C")
		}
	}},
	{"eraseChars minimum one", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{rows: 5, cols: 5, scrollback: 5000})
		for _, c := range "ABC" {
			_ = c
			t.gtPrint(c)
		}
		t.setCursorPos(1, 1)
		// t.clearDirty()
		t.eraseChars1(0)
		t.gtPrint('X')
		// try testing.expect(t.isDirty(.{ .active = .{ .x = 0, .y = 0 } }))
		{
			str := t.plain()
			equal(tt, str, "XBC")
		}
	}},
	{"eraseChars beyond screen edge", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{rows: 5, cols: 5, scrollback: 5000})
		for _, c := range "  ABC" {
			_ = c
			t.gtPrint(c)
		}
		t.setCursorPos(1, 4)
		t.eraseChars1(10)
		{
			str := t.plain()
			equal(tt, str, "  A")
		}
	}},
	{"eraseChars wide character", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{rows: 5, cols: 5, scrollback: 5000})
		t.gtPrint('橋')
		for _, c := range "BC" {
			_ = c
			t.gtPrint(c)
		}
		t.setCursorPos(1, 1)
		t.eraseChars1(1)
		t.gtPrint('X')
		{
			str := t.plain()
			equal(tt, str, "X BC")
		}
	}},
	{"eraseChars resets pending wrap", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{rows: 5, cols: 5, scrollback: 5000})
		for _, c := range "ABCDE" {
			_ = c
			t.gtPrint(c)
		}
		check(tt, t.scr.cur.pending)
		t.eraseChars1(1)
		check(tt, !t.scr.cur.pending)
		t.gtPrint('X')
		{
			str := t.plain()
			equal(tt, str, "ABCDX")
		}
	}},
	{"eraseChars resets wrap", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{rows: 5, cols: 5, scrollback: 5000})
		for _, c := range "ABCDE123" {
			_ = c
			t.gtPrint(c)
		}
		{
			list_cell := t.cellAt("active", 0, 0)
			_ = list_cell
			row := list_cell.row
			_ = row
			check(tt, row.wrap())
		}
		t.setCursorPos(1, 1)
		t.eraseChars1(1)
		{
			list_cell := t.cellAt("active", 0, 0)
			_ = list_cell
			row := list_cell.row
			_ = row
			check(tt, !row.wrap())
		}
		t.gtPrint('X')
		{
			str := t.plain()
			equal(tt, str, "XBCDE\n123")
		}
	}},
	{"eraseChars preserves background sgr", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{cols: 10, rows: 10, scrollback: 5000})
		for _, c := range "ABC" {
			_ = c
			t.gtPrint(c)
		}
		t.setCursorPos(1, 1)
		t.Write([]byte("\x1b[48;2;255;0;0m"))
		t.eraseChars1(2)
		{
			str := t.plain()
			equal(tt, str, "  C")
			{
				list_cell := t.cellAt("active", 0, 0)
				_ = list_cell
				check(tt, list_cell.cell.bgOnly())
				equal(tt, list_cell.cell.bgRGB(), RGB{0xFF, 0, 0})
			}
			{
				list_cell := t.cellAt("active", 1, 0)
				_ = list_cell
				check(tt, list_cell.cell.bgOnly())
				equal(tt, list_cell.cell.bgRGB(), RGB{0xFF, 0, 0})
			}
		}
	}},
	{"eraseChars protected attributes respected with iso", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{rows: 5, cols: 5, scrollback: 5000})
		t.gtProtect("iso")
		for _, c := range "ABC" {
			_ = c
			t.gtPrint(c)
		}
		t.setCursorPos(1, 1)
		t.eraseChars1(2)
		{
			str := t.plain()
			equal(tt, str, "ABC")
		}
	}},
	{"eraseChars protected attributes ignored with dec most recent", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{rows: 5, cols: 5, scrollback: 5000})
		t.gtProtect("iso")
		for _, c := range "ABC" {
			_ = c
			t.gtPrint(c)
		}
		t.gtProtect("dec")
		t.gtProtect("off")
		t.setCursorPos(1, 1)
		t.eraseChars1(2)
		{
			str := t.plain()
			equal(tt, str, "  C")
		}
	}},
	{"eraseChars protected attributes ignored with dec set", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{rows: 5, cols: 5, scrollback: 5000})
		t.gtProtect("dec")
		for _, c := range "ABC" {
			_ = c
			t.gtPrint(c)
		}
		t.setCursorPos(1, 1)
		t.eraseChars1(2)
		{
			str := t.plain()
			equal(tt, str, "  C")
		}
	}},
	{"eraseChars wide char boundary conditions", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{rows: 1, cols: 8, scrollback: 5000})
		t.gtString("😀a😀b😀")
		{
			str := t.plain()
			equal(tt, str, "😀a😀b😀")
		}
		t.setCursorPos(1, 2)
		t.eraseChars1(3)
		// t.screens.active.cursor.page_pin.node.page().assertIntegrity()
		{
			str := t.plain()
			equal(tt, str, "     b😀")
		}
	}},
	{"eraseChars wide char splits proper cell boundaries", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{rows: 1, cols: 30, scrollback: 5000})
		t.gtString("x食べて下さい")
		{
			str := t.plain()
			equal(tt, str, "x食べて下さい")
		}
		t.setCursorPos(1, 6)
		t.eraseChars1(4)
		// t.screens.active.cursor.page_pin.node.page().assertIntegrity()
		{
			str := t.plain()
			equal(tt, str, "x食べ    さい")
		}
	}},
	{"eraseChars wide char wrap boundary conditions", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{rows: 3, cols: 8, scrollback: 5000})
		t.gtString(".......😀abcde😀......")
		{
			str := t.plain()
			equal(tt, str, ".......\n😀abcde\n😀......")
			unwrapped := t.unwrapped()
			equal(tt, unwrapped, ".......😀abcde😀......")
		}
		t.setCursorPos(2, 2)
		t.eraseChars1(3)
		// t.screens.active.cursor.page_pin.node.page().assertIntegrity()
		{
			str := t.plain()
			equal(tt, str, ".......\n    cde\n😀......")
			unwrapped := t.unwrapped()
			equal(tt, unwrapped, ".......     cde\n😀......")
		}
	}},
	{"eraseChars clearing wrapped wide char marks spacer head row dirty", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{rows: 3, cols: 5, scrollback: 5000})
		t.gtString("ABCD字")
		{
			list_cell := t.cellAt("screen", 4, 0)
			_ = list_cell
			equal(tt, list_cell.cell.wide(), SpacerHead)
			check(tt, list_cell.row.wrap())
		}
		t.setCursorPos(2, 1)
		// t.clearDirty()
		t.eraseChars1(1)
		// t.screens.active.cursor.page_pin.node.page().assertIntegrity()
		// try testing.expect(t.isDirty(.{ .screen = .{ .x = 0, .y = 0 } }))
		// try testing.expect(t.isDirty(.{ .screen = .{ .x = 0, .y = 1 } }))
		// try testing.expect(!t.isDirty(.{ .screen = .{ .x = 0, .y = 2 } }))
		{
			list_cell := t.cellAt("screen", 4, 0)
			_ = list_cell
			equal(tt, list_cell.cell.wide(), Narrow)
		}
	}},
	{"reverseIndex", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{cols: 2, rows: 5, scrollback: 5000})
		t.gtPrint('A')
		t.carriageReturn()
		t.gtLineFeed()
		t.gtPrint('B')
		t.carriageReturn()
		t.gtLineFeed()
		t.gtPrint('C')
		t.reverseIndex()
		t.gtPrint('D')
		t.carriageReturn()
		t.gtLineFeed()
		t.carriageReturn()
		t.gtLineFeed()
		{
			str := t.plain()
			equal(tt, str, "A\nBD\nC")
		}
	}},
	{"reverseIndex from the top", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{cols: 2, rows: 5, scrollback: 5000})
		t.gtPrint('A')
		t.carriageReturn()
		t.gtLineFeed()
		t.gtPrint('B')
		t.carriageReturn()
		t.gtLineFeed()
		t.carriageReturn()
		t.gtLineFeed()
		t.setCursorPos(1, 1)
		t.reverseIndex()
		t.gtPrint('D')
		t.carriageReturn()
		t.gtLineFeed()
		t.setCursorPos(1, 1)
		t.reverseIndex()
		t.gtPrint('E')
		t.carriageReturn()
		t.gtLineFeed()
		{
			str := t.plain()
			equal(tt, str, "E\nD\nA\nB")
		}
	}},
	{"reverseIndex top of scrolling region", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{cols: 2, rows: 10, scrollback: 5000})
		t.setCursorPos(2, 1)
		t.gtPrint('A')
		t.carriageReturn()
		t.gtLineFeed()
		t.gtPrint('B')
		t.carriageReturn()
		t.gtLineFeed()
		t.gtPrint('C')
		t.carriageReturn()
		t.gtLineFeed()
		t.gtPrint('D')
		t.carriageReturn()
		t.gtLineFeed()
		t.gtMargins(2, 5)
		t.setCursorPos(2, 1)
		t.reverseIndex()
		t.gtPrint('X')
		{
			str := t.plain()
			equal(tt, str, "\nX\nA\nB\nC")
		}
	}},
	{"reverseIndex top of screen", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{rows: 5, cols: 5, scrollback: 5000})
		t.gtPrint('A')
		t.setCursorPos(2, 1)
		t.gtPrint('B')
		t.setCursorPos(3, 1)
		t.gtPrint('C')
		t.setCursorPos(1, 1)
		t.reverseIndex()
		t.gtPrint('X')
		{
			str := t.plain()
			equal(tt, str, "X\nA\nB\nC")
		}
	}},
	{"reverseIndex not top of screen", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{rows: 5, cols: 5, scrollback: 5000})
		t.gtPrint('A')
		t.setCursorPos(2, 1)
		t.gtPrint('B')
		t.setCursorPos(3, 1)
		t.gtPrint('C')
		t.setCursorPos(2, 1)
		t.reverseIndex()
		t.gtPrint('X')
		{
			str := t.plain()
			equal(tt, str, "X\nB\nC")
		}
	}},
	{"reverseIndex top/bottom margins", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{rows: 5, cols: 5, scrollback: 5000})
		t.gtPrint('A')
		t.setCursorPos(2, 1)
		t.gtPrint('B')
		t.setCursorPos(3, 1)
		t.gtPrint('C')
		t.gtMargins(2, 3)
		t.setCursorPos(2, 1)
		t.reverseIndex()
		{
			str := t.plain()
			equal(tt, str, "A\n\nB")
		}
	}},
	{"reverseIndex outside top/bottom margins", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{rows: 5, cols: 5, scrollback: 5000})
		t.gtPrint('A')
		t.setCursorPos(2, 1)
		t.gtPrint('B')
		t.setCursorPos(3, 1)
		t.gtPrint('C')
		t.gtMargins(2, 3)
		t.setCursorPos(1, 1)
		t.reverseIndex()
		{
			str := t.plain()
			equal(tt, str, "A\nB\nC")
		}
	}},
	{"reverseIndex left/right margins", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{rows: 5, cols: 5, scrollback: 5000})
		t.gtString("ABC")
		t.setCursorPos(2, 1)
		t.gtString("DEF")
		t.setCursorPos(3, 1)
		t.gtString("GHI")
		t.modes[modeMargins] = true
		t.gtSideMargins(2, 3)
		t.setCursorPos(1, 2)
		t.reverseIndex()
		{
			str := t.plain()
			equal(tt, str, "A\nDBC\nGEF\n HI")
		}
	}},
	{"reverseIndex outside left/right margins", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{rows: 5, cols: 5, scrollback: 5000})
		t.gtString("ABC")
		t.setCursorPos(2, 1)
		t.gtString("DEF")
		t.setCursorPos(3, 1)
		t.gtString("GHI")
		t.modes[modeMargins] = true
		t.gtSideMargins(2, 3)
		t.setCursorPos(1, 1)
		t.reverseIndex()
		{
			str := t.plain()
			equal(tt, str, "ABC\nDEF\nGHI")
		}
	}},
	{"index", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{cols: 2, rows: 5, scrollback: 5000})
		t.index()
		t.gtPrint('A')
		// try testing.expect(t.isDirty(.{ .active = .{ .x = 0, .y = 0 } }))
		// try testing.expect(t.isDirty(.{ .active = .{ .x = 0, .y = 1 } }))
		{
			str := t.plain()
			equal(tt, str, "\nA")
		}
	}},
	{"index from the bottom", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{cols: 2, rows: 5, scrollback: 5000})
		t.setCursorPos(5, 1)
		t.gtPrint('A')
		t.cursorLeft(1)
		// t.clearDirty()
		t.index()
		t.gtPrint('B')
		// try testing.expect(t.isDirty(.{ .active = .{ .x = 0, .y = 3 } }))
		// try testing.expect(t.isDirty(.{ .active = .{ .x = 0, .y = 4 } }))
		{
			str := t.plain()
			equal(tt, str, "\n\n\nA\nB")
		}
	}},
	{"index scrolling with hyperlink", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{cols: 2, rows: 5, scrollback: 5000})
		t.setCursorPos(5, 1)
		t.gtLink("http://example.com", "")
		t.gtPrint('A')
		t.gtLink("", "")
		t.cursorLeft(1)
		t.index()
		t.gtPrint('B')
		{
			str := t.plain()
			equal(tt, str, "\n\n\nA\nB")
		}
		{
			list_cell := t.cellAt("viewport", 0, 3)
			_ = list_cell
			row := list_cell.row
			_ = row
			check(tt, row.hyperlink())
			cell := list_cell.cell
			_ = cell
			check(tt, cell.hyperlink())
			id := cell.linkID()
			_ = id
			equal(tt, id, 1)
		}
		{
			list_cell := t.cellAt("viewport", 0, 4)
			_ = list_cell
			row := list_cell.row
			_ = row
			check(tt, !row.hyperlink())
			cell := list_cell.cell
			_ = cell
			check(tt, !cell.hyperlink())
			id := cell.linkID()
			_ = id
			check(tt, id == 0)
		}
	}},
	{"index outside of scrolling region", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{cols: 2, rows: 5, scrollback: 5000})
		equal(tt, t.scr.cur.y, 0)
		t.gtMargins(2, 5)
		t.index()
		equal(tt, t.scr.cur.y, 1)
	}},
	{"index from the bottom outside of scroll region", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{cols: 2, rows: 5, scrollback: 5000})
		t.gtMargins(1, 2)
		t.setCursorPos(5, 1)
		t.gtPrint('A')
		// t.clearDirty()
		t.index()
		t.gtPrint('B')
		// try testing.expect(t.isDirty(.{ .active = .{ .x = 0, .y = 4 } }))
		{
			str := t.plain()
			equal(tt, str, "\n\n\n\nAB")
		}
	}},
	{"index no scroll region, top of screen", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{rows: 5, cols: 5, scrollback: 5000})
		t.gtPrint('A')
		// t.clearDirty()
		t.index()
		t.gtPrint('X')
		// try testing.expect(t.isDirty(.{ .active = .{ .x = 0, .y = 0 } }))
		// try testing.expect(t.isDirty(.{ .active = .{ .x = 0, .y = 1 } }))
		{
			str := t.plain()
			equal(tt, str, "A\n X")
		}
	}},
	{"index bottom of primary screen", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{rows: 5, cols: 5, scrollback: 5000})
		t.setCursorPos(5, 1)
		t.gtPrint('A')
		// t.clearDirty()
		t.index()
		t.gtPrint('X')
		// try testing.expect(t.isDirty(.{ .active = .{ .x = 0, .y = 3 } }))
		// try testing.expect(t.isDirty(.{ .active = .{ .x = 0, .y = 4 } }))
		{
			str := t.plain()
			equal(tt, str, "\n\n\nA\n X")
		}
	}},
	{"index bottom of primary screen background sgr", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{rows: 5, cols: 5, scrollback: 5000})
		t.setCursorPos(5, 1)
		t.gtPrint('A')
		t.Write([]byte("\x1b[48;2;255;0;0m"))
		t.index()
		{
			str := t.plain()
			equal(tt, str, "\n\n\nA")
			for _, x := range upTo(0, 5) {
				_ = x
				list_cell := t.cellAt("active", x, 4)
				_ = list_cell
				check(tt, list_cell.cell.bgOnly())
				equal(tt, list_cell.cell.bgRGB(), RGB{0xFF, 0, 0})
			}
		}
	}},
	{"index inside scroll region", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{rows: 5, cols: 5, scrollback: 5000})
		t.gtMargins(1, 3)
		t.gtPrint('A')
		// t.clearDirty()
		t.index()
		t.gtPrint('X')
		// try testing.expect(t.isDirty(.{ .active = .{ .x = 0, .y = 0 } }))
		// try testing.expect(t.isDirty(.{ .active = .{ .x = 0, .y = 1 } }))
		{
			str := t.plain()
			equal(tt, str, "A\n X")
		}
	}},
	{"index bottom of scroll region with hyperlinks", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{rows: 5, cols: 5, scrollback: 5000})
		t.gtMargins(1, 2)
		t.gtPrint('A')
		t.index()
		t.carriageReturn()
		t.gtLink("http://example.com", "")
		t.gtPrint('B')
		t.gtLink("", "")
		t.index()
		t.carriageReturn()
		t.gtPrint('C')
		{
			str := t.plain()
			equal(tt, str, "B\nC")
		}
		{
			list_cell := t.cellAt("viewport", 0, 0)
			_ = list_cell
			row := list_cell.row
			_ = row
			check(tt, row.hyperlink())
			cell := list_cell.cell
			_ = cell
			check(tt, cell.hyperlink())
			id := cell.linkID()
			_ = id
			equal(tt, id, 1)
		}
		{
			list_cell := t.cellAt("viewport", 0, 1)
			_ = list_cell
			row := list_cell.row
			_ = row
			check(tt, !row.hyperlink())
			cell := list_cell.cell
			_ = cell
			check(tt, !cell.hyperlink())
			id := cell.linkID()
			_ = id
			check(tt, id == 0)
		}
	}},
	{"index bottom of scroll region clear hyperlinks", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{rows: 5, cols: 5, scrollback: 0})
		t.gtMargins(2, 3)
		t.setCursorPos(2, 1)
		t.gtLink("http://example.com", "")
		t.gtPrint('A')
		t.gtLink("", "")
		t.index()
		t.carriageReturn()
		t.gtPrint('B')
		t.index()
		t.carriageReturn()
		t.gtPrint('C')
		{
			str := t.plain()
			equal(tt, str, "\nB\nC")
		}
		for _, y := range upTo(1, 3) {
			_ = y
			list_cell := t.cellAt("viewport", 0, y)
			_ = list_cell
			row := list_cell.row
			_ = row
			check(tt, !row.hyperlink())
			cell := list_cell.cell
			_ = cell
			check(tt, !cell.hyperlink())
			id := cell.linkID()
			_ = id
			check(tt, id == 0)
			// try testing.expectEqual(0, page.hyperlink_set.count())
		}
	}},
	{"index bottom of scroll region with background SGR", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{rows: 5, cols: 5, scrollback: 5000})
		t.gtMargins(1, 3)
		t.setCursorPos(4, 1)
		t.gtPrint('B')
		t.setCursorPos(3, 1)
		t.gtPrint('A')
		t.Write([]byte("\x1b[48;2;255;0;0m"))
		t.index()
		{
			str := t.plain()
			equal(tt, str, "\nA\n\nB")
		}
		for _, x := range upTo(0, t.cols) {
			_ = x
			list_cell := t.cellAt("active", x, 2)
			_ = list_cell
			check(tt, list_cell.cell.bgOnly())
			equal(tt, list_cell.cell.bgRGB(), RGB{0xFF, 0, 0})
		}
	}},
	{"index bottom of primary screen with scroll region", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{rows: 5, cols: 5, scrollback: 5000})
		t.gtMargins(1, 3)
		t.setCursorPos(3, 1)
		t.gtPrint('A')
		t.setCursorPos(5, 1)
		// t.clearDirty()
		t.index()
		t.index()
		t.index()
		t.gtPrint('X')
		for _, y := range upTo(0, 4) {
			_ = y
			// try testing.expect(!t.isDirty(.{ .active = .{ .x = 0, .y = @intCast(y), } }))
		}
		// try testing.expect(t.isDirty(.{ .active = .{ .x = 0, .y = 4 } }))
		{
			str := t.plain()
			equal(tt, str, "\n\nA\n\nX")
		}
	}},
	{"index outside left/right margin", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{cols: 10, rows: 5, scrollback: 5000})
		t.gtMargins(1, 3)
		t.left = 3
		t.right = 5
		t.setCursorPos(3, 3)
		t.gtPrint('A')
		t.setCursorPos(3, 1)
		// t.clearDirty()
		t.index()
		t.gtPrint('X')
		// try testing.expect(t.isDirty(.{ .active = .{ .x = 0, .y = 2 } }))
		{
			str := t.plain()
			equal(tt, str, "\n\nX A")
		}
	}},
	{"index inside left/right margin", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{cols: 10, rows: 5, scrollback: 5000})
		t.gtString("AAAAAA")
		t.carriageReturn()
		t.gtLineFeed()
		t.gtString("AAAAAA")
		t.carriageReturn()
		t.gtLineFeed()
		t.gtString("AAAAAA")
		t.modes[modeMargins] = true
		t.gtMargins(1, 3)
		t.gtSideMargins(1, 3)
		t.setCursorPos(3, 1)
		// t.clearDirty()
		t.index()
		// try testing.expect(t.isDirty(.{ .active = .{ .x = 0, .y = 0 } }))
		// try testing.expect(t.isDirty(.{ .active = .{ .x = 0, .y = 1 } }))
		// try testing.expect(t.isDirty(.{ .active = .{ .x = 0, .y = 2 } }))
		equal(tt, t.scr.cur.y, 2)
		equal(tt, t.scr.cur.x, 0)
		{
			str := t.plain()
			equal(tt, str, "AAAAAA\nAAAAAA\n   AAA")
		}
	}},
	{"index bottom of scroll region creates scrollback", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{rows: 5, cols: 5, scrollback: 5000})
		t.gtMargins(1, 3)
		t.gtString("1\n2\n3")
		t.setCursorPos(4, 1)
		t.gtPrint('X')
		t.setCursorPos(3, 1)
		t.index()
		t.gtPrint('Y')
		{
			str := t.screen()
			equal(tt, str, "2\n3\nY\nX")
		}
		{
			str := t.all()
			equal(tt, str, "1\n2\n3\nY\nX")
		}
	}},
	{"index bottom of scroll region no scrollback", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{rows: 5, cols: 5, scrollback: 0})
		t.gtMargins(1, 3)
		t.setCursorPos(4, 1)
		t.gtPrint('B')
		t.setCursorPos(3, 1)
		t.gtPrint('A')
		// t.clearDirty()
		t.index()
		t.gtPrint('X')
		{
			str := t.plain()
			equal(tt, str, "\nA\n X\nB")
		}
	}},
	{"index bottom of scroll region blank line preserves SGR", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{rows: 5, cols: 5, scrollback: 5000})
		t.gtMargins(1, 3)
		t.gtString("1\n2\n3")
		t.setCursorPos(4, 1)
		t.gtPrint('X')
		t.setCursorPos(3, 1)
		t.Write([]byte("\x1b[48;2;255;0;0m"))
		t.index()
		{
			str := t.screen()
			equal(tt, str, "2\n3\n\nX")
		}
		{
			str := t.all()
			equal(tt, str, "1\n2\n3\n\nX")
		}
		for _, x := range upTo(0, t.cols) {
			_ = x
			list_cell := t.cellAt("active", x, 2)
			_ = list_cell
			check(tt, list_cell.cell.bgOnly())
			equal(tt, list_cell.cell.bgRGB(), RGB{0xFF, 0, 0})
		}
	}},
	{"index bottom of scroll region with top margin and background SGR", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{rows: 5, cols: 5, scrollback: 5000})
		t.gtString("1\n2\n3\n4\n5")
		t.gtMargins(2, 4)
		t.setCursorPos(4, 1)
		t.Write([]byte("\x1b[48;2;255;0;0m"))
		t.index()
		{
			str := t.plain()
			equal(tt, str, "1\n3\n4\n\n5")
		}
		equal(tt, t.scr.cur.y, 3)
		for _, x := range upTo(0, t.cols) {
			_ = x
			list_cell := t.cellAt("active", x, 3)
			_ = list_cell
			check(tt, list_cell.cell.bgOnly())
			equal(tt, list_cell.cell.bgRGB(), RGB{0xFF, 0, 0})
		}
	}},
	{"index bottom of alt screen full region", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{rows: 3, cols: 5, scrollback: 5000})
		t.setMode(modeAltScreen1049, true)
		t.gtString("A\nB\nC")
		t.index()
		t.carriageReturn()
		t.gtPrint('D')
		{
			str := t.plain()
			equal(tt, str, "B\nC\nD")
		}
		{
			str := t.all()
			equal(tt, str, "B\nC\nD")
		}
		t.setMode(modeAltScreen1049, false)
		{
			str := t.plain()
			equal(tt, str, "")
		}
	}},
	{"index bottom of alt screen top region", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{rows: 5, cols: 5, scrollback: 5000})
		t.setMode(modeAltScreen1049, true)
		t.gtString("1\n2\n3\n4\n5")
		t.gtMargins(1, 4)
		t.setCursorPos(4, 1)
		t.index()
		t.gtPrint('X')
		{
			str := t.plain()
			equal(tt, str, "2\n3\n4\nX\n5")
		}
		{
			str := t.all()
			equal(tt, str, "2\n3\n4\nX\n5")
		}
	}},
	{"scrollUp top region no scrollback", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{rows: 5, cols: 5, scrollback: 0})
		t.gtString("A\nB\nC\nD\nE")
		t.gtMargins(1, 3)
		t.scrollUp(1)
		{
			str := t.plain()
			equal(tt, str, "B\nC\n\nD\nE")
		}
		{
			str := t.all()
			equal(tt, str, "B\nC\n\nD\nE")
		}
	}},
	{"cursorUp basic", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{rows: 5, cols: 5, scrollback: 5000})
		t.setCursorPos(3, 1)
		t.gtPrint('A')
		t.cursorUp(10)
		t.gtPrint('X')
		{
			str := t.plain()
			equal(tt, str, " X\n\nA")
		}
	}},
	{"cursorUp below top scroll margin", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{rows: 5, cols: 5, scrollback: 5000})
		t.gtMargins(2, 4)
		t.setCursorPos(3, 1)
		t.gtPrint('A')
		t.cursorUp(5)
		t.gtPrint('X')
		{
			str := t.plain()
			equal(tt, str, "\n X\nA")
		}
	}},
	{"cursorUp above top scroll margin", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{rows: 5, cols: 5, scrollback: 5000})
		t.gtMargins(3, 5)
		t.setCursorPos(3, 1)
		t.gtPrint('A')
		t.setCursorPos(2, 1)
		t.cursorUp(10)
		t.gtPrint('X')
		{
			str := t.plain()
			equal(tt, str, "X\n\nA")
		}
	}},
	{"cursorUp resets wrap", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{rows: 5, cols: 5, scrollback: 5000})
		for _, c := range "ABCDE" {
			_ = c
			t.gtPrint(c)
		}
		check(tt, t.scr.cur.pending)
		t.cursorUp(1)
		check(tt, !t.scr.cur.pending)
		t.gtPrint('X')
		{
			str := t.plain()
			equal(tt, str, "ABCDX")
		}
	}},
	{"cursorLeft no wrap", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{cols: 10, rows: 5, scrollback: 5000})
		t.gtPrint('A')
		t.carriageReturn()
		t.gtLineFeed()
		t.gtPrint('B')
		t.cursorLeft(10)
		{
			str := t.plain()
			equal(tt, str, "A\nB")
		}
	}},
	{"cursorLeft stops at left margin", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{rows: 5, cols: 5, scrollback: 5000})
		t.left = 2
		t.setCursorPos(1, 4)
		t.cursorLeft(100)
		t.gtPrint('X')
		{
			str := t.plain()
			equal(tt, str, "  X")
		}
	}},
	{"cursorLeft left of left margin", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{rows: 5, cols: 5, scrollback: 5000})
		t.left = 3
		t.setCursorPos(1, 3)
		t.cursorLeft(100)
		t.gtPrint('X')
		{
			str := t.plain()
			equal(tt, str, "X")
		}
	}},
	{"backspace at left margin", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{rows: 5, cols: 5, scrollback: 5000})
		t.left = 2
		t.setCursorPos(1, 3)
		t.backspace()
		t.gtPrint('X')
		{
			str := t.plain()
			equal(tt, str, "  X")
		}
	}},
	{"cursorLeft unsets pending wrap state", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{rows: 5, cols: 5, scrollback: 5000})
		for _, c := range "ABCDE" {
			_ = c
			t.gtPrint(c)
		}
		check(tt, t.scr.cur.pending)
		t.cursorLeft(1)
		check(tt, !t.scr.cur.pending)
		t.gtPrint('X')
		{
			str := t.plain()
			equal(tt, str, "ABCXE")
		}
	}},
	{"cursorLeft unsets pending wrap state with longer jump", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{rows: 5, cols: 5, scrollback: 5000})
		for _, c := range "ABCDE" {
			_ = c
			t.gtPrint(c)
		}
		check(tt, t.scr.cur.pending)
		t.cursorLeft(3)
		check(tt, !t.scr.cur.pending)
		t.gtPrint('X')
		{
			str := t.plain()
			equal(tt, str, "AXCDE")
		}
	}},
	{"cursorLeft reverse wrap with pending wrap state", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{rows: 5, cols: 5, scrollback: 5000})
		t.modes[modeWrap] = true
		t.modes[modeReverseWrap] = true
		for _, c := range "ABCDE" {
			_ = c
			t.gtPrint(c)
		}
		check(tt, t.scr.cur.pending)
		t.cursorLeft(1)
		check(tt, !t.scr.cur.pending)
		t.gtPrint('X')
		{
			str := t.plain()
			equal(tt, str, "ABCDX")
		}
	}},
	{"cursorLeft reverse wrap with pending wrap above top margin", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{rows: 5, cols: 5, scrollback: 5000})
		t.modes[modeWrap] = true
		t.modes[modeReverseWrap] = true
		t.modes[modeMargins] = true
		t.gtSideMargins(1, 2)
		for _, c := range "AB" {
			_ = c
			t.gtPrint(c)
		}
		t.saveCursor()
		t.gtSideMargins(2, 5)
		t.gtMargins(3, 5)
		t.restoreCursor()
		check(tt, t.scr.cur.pending)
		t.cursorLeft(1)
		check(tt, !t.scr.cur.pending)
		equal(tt, t.scr.cur.x, 1)
		equal(tt, t.scr.cur.y, 0)
		t.gtPrint('X')
		{
			str := t.plain()
			equal(tt, str, "AX")
		}
	}},
	{"cursorLeft reverse wrap extended with pending wrap state", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{rows: 5, cols: 5, scrollback: 5000})
		t.modes[modeWrap] = true
		t.modes[modeReverseWrapExtended] = true
		for _, c := range "ABCDE" {
			_ = c
			t.gtPrint(c)
		}
		check(tt, t.scr.cur.pending)
		t.cursorLeft(1)
		check(tt, !t.scr.cur.pending)
		t.gtPrint('X')
		{
			str := t.plain()
			equal(tt, str, "ABCDX")
		}
	}},
	{"cursorLeft reverse wrap", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{rows: 5, cols: 5, scrollback: 5000})
		t.modes[modeWrap] = true
		t.modes[modeReverseWrap] = true
		for _, c := range "ABCDE1" {
			_ = c
			t.gtPrint(c)
		}
		t.cursorLeft(2)
		t.gtPrint('X')
		check(tt, t.scr.cur.pending)
		{
			str := t.plain()
			equal(tt, str, "ABCDX\n1")
		}
	}},
	{"cursorLeft reverse wrap with no soft wrap", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{rows: 5, cols: 5, scrollback: 5000})
		t.modes[modeWrap] = true
		t.modes[modeReverseWrap] = true
		for _, c := range "ABCDE" {
			_ = c
			t.gtPrint(c)
		}
		t.carriageReturn()
		t.gtLineFeed()
		t.gtPrint('1')
		t.cursorLeft(2)
		t.gtPrint('X')
		{
			str := t.plain()
			equal(tt, str, "ABCDE\nX")
		}
	}},
	{"cursorLeft reverse wrap before left margin", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{rows: 5, cols: 5, scrollback: 5000})
		t.modes[modeWrap] = true
		t.modes[modeReverseWrap] = true
		t.gtMargins(3, 0)
		t.cursorLeft(1)
		t.gtPrint('X')
		{
			str := t.plain()
			equal(tt, str, "\n\nX")
		}
	}},
	{"cursorLeft extended reverse wrap", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{rows: 5, cols: 5, scrollback: 5000})
		t.modes[modeWrap] = true
		t.modes[modeReverseWrapExtended] = true
		for _, c := range "ABCDE" {
			_ = c
			t.gtPrint(c)
		}
		t.carriageReturn()
		t.gtLineFeed()
		t.gtPrint('1')
		t.cursorLeft(2)
		t.gtPrint('X')
		{
			str := t.plain()
			equal(tt, str, "ABCDX\n1")
		}
	}},
	{"cursorLeft extended reverse wrap bottom wraparound", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{cols: 5, rows: 3, scrollback: 5000})
		t.modes[modeWrap] = true
		t.modes[modeReverseWrapExtended] = true
		for _, c := range "ABCDE" {
			_ = c
			t.gtPrint(c)
		}
		t.carriageReturn()
		t.gtLineFeed()
		t.gtPrint('1')
		t.cursorLeft(1 + t.cols + 1)
		t.gtPrint('X')
		{
			str := t.plain()
			equal(tt, str, "ABCDE\n1\n    X")
		}
	}},
	{"cursorLeft extended reverse wrap is priority if both set", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{cols: 5, rows: 3, scrollback: 5000})
		t.modes[modeWrap] = true
		t.modes[modeReverseWrap] = true
		t.modes[modeReverseWrapExtended] = true
		for _, c := range "ABCDE" {
			_ = c
			t.gtPrint(c)
		}
		t.carriageReturn()
		t.gtLineFeed()
		t.gtPrint('1')
		t.cursorLeft(1 + t.cols + 1)
		t.gtPrint('X')
		{
			str := t.plain()
			equal(tt, str, "ABCDE\n1\n    X")
		}
	}},
	{"cursorLeft extended reverse wrap above top scroll region", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{rows: 5, cols: 5, scrollback: 5000})
		t.modes[modeWrap] = true
		t.modes[modeReverseWrapExtended] = true
		t.gtMargins(3, 0)
		t.setCursorPos(2, 1)
		t.cursorLeft(1000)
		equal(tt, t.scr.cur.x, 0)
		equal(tt, t.scr.cur.y, 0)
	}},
	{"cursorLeft reverse wrap on first row", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{rows: 5, cols: 5, scrollback: 5000})
		t.modes[modeWrap] = true
		t.modes[modeReverseWrap] = true
		t.gtMargins(3, 0)
		t.setCursorPos(1, 2)
		t.cursorLeft(1000)
		equal(tt, t.scr.cur.x, 0)
		equal(tt, t.scr.cur.y, 0)
	}},
	{"cursorDown basic", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{rows: 5, cols: 5, scrollback: 5000})
		t.gtPrint('A')
		t.cursorDown(10)
		t.gtPrint('X')
		{
			str := t.plain()
			equal(tt, str, "A\n\n\n\n X")
		}
	}},
	{"cursorDown above bottom scroll margin", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{rows: 5, cols: 5, scrollback: 5000})
		t.gtMargins(1, 3)
		t.gtPrint('A')
		t.cursorDown(10)
		t.gtPrint('X')
		{
			str := t.plain()
			equal(tt, str, "A\n\n X")
		}
	}},
	{"cursorDown below bottom scroll margin", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{rows: 5, cols: 5, scrollback: 5000})
		t.gtMargins(1, 3)
		t.gtPrint('A')
		t.setCursorPos(4, 1)
		t.cursorDown(10)
		t.gtPrint('X')
		{
			str := t.plain()
			equal(tt, str, "A\n\n\n\nX")
		}
	}},
	{"cursorDown resets wrap", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{rows: 5, cols: 5, scrollback: 5000})
		for _, c := range "ABCDE" {
			_ = c
			t.gtPrint(c)
		}
		check(tt, t.scr.cur.pending)
		t.cursorDown(1)
		check(tt, !t.scr.cur.pending)
		t.gtPrint('X')
		{
			str := t.plain()
			equal(tt, str, "ABCDE\n    X")
		}
	}},
	{"cursorRight resets wrap", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{rows: 5, cols: 5, scrollback: 5000})
		for _, c := range "ABCDE" {
			_ = c
			t.gtPrint(c)
		}
		check(tt, t.scr.cur.pending)
		t.cursorRight(1)
		check(tt, !t.scr.cur.pending)
		t.gtPrint('X')
		{
			str := t.plain()
			equal(tt, str, "ABCDX")
		}
	}},
	{"cursorRight to the edge of screen", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{rows: 5, cols: 5, scrollback: 5000})
		t.cursorRight(100)
		t.gtPrint('X')
		{
			str := t.plain()
			equal(tt, str, "    X")
		}
	}},
	{"cursorRight left of right margin", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{rows: 5, cols: 5, scrollback: 5000})
		t.right = 2
		t.cursorRight(100)
		t.gtPrint('X')
		{
			str := t.plain()
			equal(tt, str, "  X")
		}
	}},
	{"cursorRight right of right margin", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{rows: 5, cols: 5, scrollback: 5000})
		t.right = 2
		t.setCursorPos(1, 4)
		t.cursorRight(100)
		t.gtPrint('X')
		{
			str := t.plain()
			equal(tt, str, "    X")
		}
	}},
	{"deleteLines colors with bg color", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{rows: 5, cols: 5, scrollback: 5000})
		t.gtString("ABC")
		t.carriageReturn()
		t.gtLineFeed()
		t.gtString("DEF")
		t.carriageReturn()
		t.gtLineFeed()
		t.gtString("GHI")
		t.setCursorPos(2, 2)
		t.Write([]byte("\x1b[48;2;255;0;0m"))
		t.deleteLines(1)
		{
			str := t.plain()
			equal(tt, str, "ABC\nGHI")
		}
		for _, x := range upTo(0, t.cols) {
			_ = x
			list_cell := t.cellAt("active", x, 4)
			_ = list_cell
			check(tt, list_cell.cell.bgOnly())
			equal(tt, list_cell.cell.bgRGB(), RGB{0xFF, 0, 0})
		}
	}},
	{"deleteLines (legacy)", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{cols: 80, rows: 80, scrollback: 5000})
		t.gtPrint('A')
		t.carriageReturn()
		t.gtLineFeed()
		t.gtPrint('B')
		t.carriageReturn()
		t.gtLineFeed()
		t.gtPrint('C')
		t.carriageReturn()
		t.gtLineFeed()
		t.gtPrint('D')
		t.cursorUp(2)
		t.deleteLines(1)
		t.gtPrint('E')
		t.carriageReturn()
		t.gtLineFeed()
		equal(tt, t.scr.cur.x, 0)
		equal(tt, t.scr.cur.y, 2)
		{
			str := t.plain()
			equal(tt, str, "A\nE\nD")
		}
	}},
	{"deleteLines with scroll region", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{cols: 80, rows: 80, scrollback: 5000})
		t.gtPrint('A')
		t.carriageReturn()
		t.gtLineFeed()
		t.gtPrint('B')
		t.carriageReturn()
		t.gtLineFeed()
		t.gtPrint('C')
		t.carriageReturn()
		t.gtLineFeed()
		t.gtPrint('D')
		t.gtMargins(1, 3)
		t.setCursorPos(1, 1)
		// t.clearDirty()
		t.deleteLines(1)
		// try testing.expect(t.isDirty(.{ .active = .{ .x = 0, .y = 0 } }))
		// try testing.expect(t.isDirty(.{ .active = .{ .x = 0, .y = 1 } }))
		// try testing.expect(t.isDirty(.{ .active = .{ .x = 0, .y = 2 } }))
		// try testing.expect(!t.isDirty(.{ .active = .{ .x = 0, .y = 3 } }))
		t.gtPrint('E')
		t.carriageReturn()
		t.gtLineFeed()
		{
			str := t.plain()
			equal(tt, str, "E\nC\n\nD")
		}
	}},
	{"deleteLines with scroll region, large count", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{cols: 80, rows: 80, scrollback: 5000})
		t.gtPrint('A')
		t.carriageReturn()
		t.gtLineFeed()
		t.gtPrint('B')
		t.carriageReturn()
		t.gtLineFeed()
		t.gtPrint('C')
		t.carriageReturn()
		t.gtLineFeed()
		t.gtPrint('D')
		t.gtMargins(1, 3)
		t.setCursorPos(1, 1)
		// t.clearDirty()
		t.deleteLines(5)
		// try testing.expect(t.isDirty(.{ .active = .{ .x = 0, .y = 0 } }))
		// try testing.expect(t.isDirty(.{ .active = .{ .x = 0, .y = 1 } }))
		// try testing.expect(t.isDirty(.{ .active = .{ .x = 0, .y = 2 } }))
		// try testing.expect(!t.isDirty(.{ .active = .{ .x = 0, .y = 3 } }))
		t.gtPrint('E')
		t.carriageReturn()
		t.gtLineFeed()
		{
			str := t.plain()
			equal(tt, str, "E\n\n\nD")
		}
	}},
	{"deleteLines with scroll region, cursor outside of region", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{cols: 80, rows: 80, scrollback: 5000})
		t.gtPrint('A')
		t.carriageReturn()
		t.gtLineFeed()
		t.gtPrint('B')
		t.carriageReturn()
		t.gtLineFeed()
		t.gtPrint('C')
		t.carriageReturn()
		t.gtLineFeed()
		t.gtPrint('D')
		t.gtMargins(1, 3)
		t.setCursorPos(4, 1)
		// t.clearDirty()
		t.deleteLines(1)
		for _, y := range upTo(0, 4) {
			_ = y
			// try testing.expect(!t.isDirty(.{ .active = .{ .x = 0, .y = @intCast(y), } }))
		}
		{
			str := t.plain()
			equal(tt, str, "A\nB\nC\nD")
		}
	}},
	{"deleteLines resets pending wrap", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{rows: 5, cols: 5, scrollback: 5000})
		for _, c := range "ABCDE" {
			_ = c
			t.gtPrint(c)
		}
		check(tt, t.scr.cur.pending)
		t.deleteLines(1)
		check(tt, !t.scr.cur.pending)
		t.gtPrint('B')
		{
			str := t.plain()
			equal(tt, str, "B")
		}
	}},
	{"deleteLines resets wrap", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{rows: 3, cols: 3, scrollback: 5000})
		t.gtPrint('1')
		t.carriageReturn()
		t.gtLineFeed()
		for _, c := range "ABCDEF" {
			_ = c
			t.gtPrint(c)
		}
		t.gtMargins(1, 2)
		t.setCursorPos(1, 1)
		t.deleteLines(1)
		t.gtPrint('X')
		{
			str := t.plain()
			equal(tt, str, "XBC\n\nDEF")
		}
		for _, y := range upTo(0, t.rows) {
			_ = y
			list_cell := t.cellAt("active", 0, y)
			_ = list_cell
			row := list_cell.row
			_ = row
			check(tt, !row.wrap())
		}
	}},
	{"deleteLines left/right scroll region", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{cols: 10, rows: 10, scrollback: 5000})
		t.gtString("ABC123")
		t.carriageReturn()
		t.gtLineFeed()
		t.gtString("DEF456")
		t.carriageReturn()
		t.gtLineFeed()
		t.gtString("GHI789")
		t.left = 1
		t.right = 3
		t.setCursorPos(2, 2)
		// t.clearDirty()
		t.deleteLines(1)
		// try testing.expect(!t.isDirty(.{ .active = .{ .x = 0, .y = 0 } }))
		for _, y := range upTo(1, 3) {
			_ = y
			// try testing.expect(t.isDirty(.{ .active = .{ .x = 0, .y = @intCast(y), } }))
		}
		{
			str := t.plain()
			equal(tt, str, "ABC123\nDHI756\nG   89")
		}
	}},
	{"deleteLines left/right scroll region from top", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{cols: 10, rows: 10, scrollback: 5000})
		t.gtString("ABC123")
		t.carriageReturn()
		t.gtLineFeed()
		t.gtString("DEF456")
		t.carriageReturn()
		t.gtLineFeed()
		t.gtString("GHI789")
		t.left = 1
		t.right = 3
		t.setCursorPos(1, 2)
		// t.clearDirty()
		t.deleteLines(1)
		for _, y := range upTo(0, 3) {
			_ = y
			// try testing.expect(t.isDirty(.{ .active = .{ .x = 0, .y = @intCast(y), } }))
		}
		{
			str := t.plain()
			equal(tt, str, "AEF423\nDHI756\nG   89")
		}
	}},
	{"deleteLines left/right scroll region high count", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{cols: 10, rows: 10, scrollback: 5000})
		t.gtString("ABC123")
		t.carriageReturn()
		t.gtLineFeed()
		t.gtString("DEF456")
		t.carriageReturn()
		t.gtLineFeed()
		t.gtString("GHI789")
		t.left = 1
		t.right = 3
		t.setCursorPos(2, 2)
		// t.clearDirty()
		t.deleteLines(100)
		// try testing.expect(!t.isDirty(.{ .active = .{ .x = 0, .y = 0 } }))
		for _, y := range upTo(1, 3) {
			_ = y
			// try testing.expect(t.isDirty(.{ .active = .{ .x = 0, .y = @intCast(y), } }))
		}
		{
			str := t.plain()
			equal(tt, str, "ABC123\nD   56\nG   89")
		}
	}},
	{"deleteLines wide character spacer head", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{cols: 5, rows: 3, scrollback: 5000})
		t.gtString("AAAAABBBB\U0001f600CCC")
		t.setCursorPos(1, 1)
		t.deleteLines(1)
		{
			str := t.plain()
			unwrapped_str := t.unwrapped()
			equal(tt, str, "BBBB\n\U0001f600CCC")
			equal(tt, unwrapped_str, "BBBB\U0001f600CCC")
		}
	}},
	{"deleteLines wide character spacer head left scroll margin", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{cols: 5, rows: 3, scrollback: 5000})
		t.gtString("AAAAABBBB\U0001f600CCC")
		t.left = 2
		t.setCursorPos(1, 3)
		t.deleteLines(1)
		{
			str := t.plain()
			unwrapped_str := t.unwrapped()
			equal(tt, str, "AABB\nBBCCC\n\U0001f600")
			equal(tt, unwrapped_str, "AABB BBCCC\U0001f600")
		}
	}},
	{"deleteLines wide character spacer head right scroll margin", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{cols: 5, rows: 3, scrollback: 5000})
		t.gtString("AAAAABBBB\U0001f600CCC")
		t.right = 3
		t.setCursorPos(1, 1)
		t.deleteLines(1)
		{
			str := t.plain()
			unwrapped_str := t.unwrapped()
			equal(tt, str, "BBBBA\n\U0001f600CC\n    C")
			equal(tt, unwrapped_str, "BBBBA\U0001f600CC     C")
		}
	}},
	{"deleteLines wide character spacer head left and right scroll margin", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{cols: 5, rows: 3, scrollback: 5000})
		t.gtString("AAAAABBBB\U0001f600CCC")
		t.right = 3
		t.left = 2
		t.setCursorPos(1, 3)
		t.deleteLines(1)
		{
			str := t.plain()
			unwrapped_str := t.unwrapped()
			equal(tt, str, "AABBA\nBBCC\n\U0001f600  C")
			equal(tt, unwrapped_str, "AABBABBCC\U0001f600  C")
		}
	}},
	{"deleteLines wide character spacer head left (< 2) and right scroll margin", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{cols: 5, rows: 3, scrollback: 5000})
		t.gtString("AAAAABBBB\U0001f600CCC")
		t.right = 3
		t.left = 1
		t.setCursorPos(1, 2)
		t.deleteLines(1)
		{
			str := t.plain()
			unwrapped_str := t.unwrapped()
			equal(tt, str, "ABBBA\nB CC\n    C")
			equal(tt, unwrapped_str, "ABBBAB CC     C")
		}
	}},
	{"deleteLines wide characters split by left/right scroll region boundaries", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{cols: 5, rows: 2, scrollback: 5000})
		t.gtString("AAAAA\n\U0001f600B\U0001f600")
		t.right = 3
		t.left = 1
		t.setCursorPos(1, 2)
		t.deleteLines(1)
		{
			str := t.plain()
			equal(tt, str, "A B A")
		}
	}},
	{"default style is empty", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{rows: 5, cols: 5, scrollback: 5000})
		t.gtPrint('A')
		{
			list_cell := t.cellAt("screen", 0, 0)
			_ = list_cell
			cell := list_cell.cell
			_ = cell
			equal(tt, cell.cp(), 'A')
			check(tt, !cell.styled())
		}
	}},
	{"bold style", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{rows: 5, cols: 5, scrollback: 5000})
		t.Write([]byte("\x1b[1m"))
		t.gtPrint('A')
		{
			list_cell := t.cellAt("screen", 0, 0)
			_ = list_cell
			cell := list_cell.cell
			_ = cell
			equal(tt, cell.cp(), 'A')
			check(tt, cell.styled())
			// try testing.expect(page.styles.refCount(page.memory, t.screens.active.cursor.style_id) > 1)
		}
	}},
	{"garbage collect overwritten", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{rows: 5, cols: 5, scrollback: 5000})
		t.Write([]byte("\x1b[1m"))
		t.gtPrint('A')
		t.setCursorPos(1, 1)
		t.Write([]byte("\x1b[0m"))
		t.gtPrint('B')
		{
			list_cell := t.cellAt("screen", 0, 0)
			_ = list_cell
			cell := list_cell.cell
			_ = cell
			equal(tt, cell.cp(), 'B')
			check(tt, !cell.styled())
		}
		// try testing.expectEqual(@as(usize, 0), page.styles.count())
	}},
	{"do not garbage collect old styles in use", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{rows: 5, cols: 5, scrollback: 5000})
		t.Write([]byte("\x1b[1m"))
		t.gtPrint('A')
		t.Write([]byte("\x1b[0m"))
		t.gtPrint('B')
		{
			list_cell := t.cellAt("screen", 1, 0)
			_ = list_cell
			cell := list_cell.cell
			_ = cell
			equal(tt, cell.cp(), 'B')
			check(tt, !cell.styled())
		}
		// try testing.expectEqual(@as(usize, 1), page.styles.count())
	}},
	{"print with style marks the row as styled", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{rows: 5, cols: 5, scrollback: 5000})
		t.Write([]byte("\x1b[1m"))
		t.gtPrint('A')
		t.Write([]byte("\x1b[0m"))
		t.gtPrint('B')
		{
			list_cell := t.cellAt("screen", 0, 0)
			_ = list_cell
			check(tt, list_cell.row.styled())
		}
	}},
	{"DECALN", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{cols: 2, rows: 2, scrollback: 5000})
		t.gtPrint('A')
		t.carriageReturn()
		t.gtLineFeed()
		t.gtPrint('B')
		t.alignmentTest()
		equal(tt, t.scr.cur.y, 0)
		equal(tt, t.scr.cur.x, 0)
		for _, y := range upTo(0, t.rows) {
			_ = y
			// try testing.expect(t.isDirty(.{ .active = .{ .x = 0, .y = @intCast(y), } }))
		}
		{
			str := t.plain()
			equal(tt, str, "EE\nEE")
		}
	}},
	{"decaln reset margins", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{cols: 3, rows: 3, scrollback: 5000})
		t.modes[modeOrigin] = true
		t.gtMargins(2, 3)
		t.alignmentTest()
		t.scrollDown(1)
		{
			str := t.plain()
			equal(tt, str, "\nEEE\nEEE")
		}
	}},
	{"decaln preserves color", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{cols: 3, rows: 3, scrollback: 5000})
		t.Write([]byte("\x1b[48;2;255;0;0m"))
		t.modes[modeOrigin] = true
		t.gtMargins(2, 3)
		t.alignmentTest()
		t.scrollDown(1)
		{
			str := t.plain()
			equal(tt, str, "\nEEE\nEEE")
		}
		{
			list_cell := t.cellAt("active", 0, 0)
			_ = list_cell
			check(tt, list_cell.cell.bgOnly())
			equal(tt, list_cell.cell.bgRGB(), RGB{0xFF, 0, 0})
		}
	}},
	{"DECALN resets graphemes with protected mode", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{cols: 3, rows: 3, scrollback: 5000})
		t.gtProtect("iso")
		t.modes[modeGraphemes] = true
		t.gtPrint(0x1F468)
		t.gtPrint(0x200D)
		t.gtPrint(0x1F469)
		t.gtPrint(0x200D)
		t.gtPrint(0x1F467)
		t.alignmentTest()
		equal(tt, t.scr.cur.y, 0)
		equal(tt, t.scr.cur.x, 0)
		check(tt, t.protected())
		// not translated: try testing.expect(t.screens.active.protected_mode == .iso)
		for _, y := range upTo(0, t.rows) {
			_ = y
			// try testing.expect(t.isDirty(.{ .active = .{ .x = 0, .y = @intCast(y), } }))
		}
		{
			str := t.plain()
			equal(tt, str, "EEE\nEEE\nEEE")
		}
	}},
	{"insertBlanks zero", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{cols: 5, rows: 2, scrollback: 5000})
		t.gtPrint('A')
		t.gtPrint('B')
		t.gtPrint('C')
		t.setCursorPos(1, 1)
		t.insertBlanks(0)
		{
			str := t.plain()
			equal(tt, str, "ABC")
		}
	}},
	{"insertBlanks", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{cols: 5, rows: 2, scrollback: 5000})
		t.gtPrint('A')
		t.gtPrint('B')
		t.gtPrint('C')
		t.setCursorPos(1, 1)
		// t.clearDirty()
		t.insertBlanks(2)
		// try testing.expect(t.isDirty(.{ .active = .{ .x = 0, .y = 0 } }))
		// try testing.expect(!t.isDirty(.{ .active = .{ .x = 0, .y = 1 } }))
		{
			str := t.plain()
			equal(tt, str, "  ABC")
		}
	}},
	{"insertBlanks pushes off end", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{cols: 3, rows: 2, scrollback: 5000})
		t.gtPrint('A')
		t.gtPrint('B')
		t.gtPrint('C')
		t.setCursorPos(1, 1)
		// t.clearDirty()
		t.insertBlanks(2)
		// try testing.expect(t.isDirty(.{ .active = .{ .x = 0, .y = 0 } }))
		{
			str := t.plain()
			equal(tt, str, "  A")
		}
	}},
	{"insertBlanks more than size", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{cols: 3, rows: 2, scrollback: 5000})
		t.gtPrint('A')
		t.gtPrint('B')
		t.gtPrint('C')
		t.setCursorPos(1, 1)
		// t.clearDirty()
		t.insertBlanks(5)
		// try testing.expect(t.isDirty(.{ .active = .{ .x = 0, .y = 0 } }))
		{
			str := t.plain()
			equal(tt, str, "")
		}
	}},
	{"insertBlanks no scroll region, fits", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{cols: 10, rows: 10, scrollback: 5000})
		for _, c := range "ABC" {
			_ = c
			t.gtPrint(c)
		}
		t.setCursorPos(1, 1)
		// t.clearDirty()
		t.insertBlanks(2)
		// try testing.expect(t.isDirty(.{ .active = .{ .x = 0, .y = 0 } }))
		{
			str := t.plain()
			equal(tt, str, "  ABC")
		}
	}},
	{"insertBlanks preserves background sgr", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{cols: 10, rows: 10, scrollback: 5000})
		for _, c := range "ABC" {
			_ = c
			t.gtPrint(c)
		}
		t.setCursorPos(1, 1)
		t.Write([]byte("\x1b[48;2;255;0;0m"))
		t.insertBlanks(2)
		{
			str := t.plain()
			equal(tt, str, "  ABC")
		}
		{
			list_cell := t.cellAt("active", 0, 0)
			_ = list_cell
			check(tt, list_cell.cell.bgOnly())
			equal(tt, list_cell.cell.bgRGB(), RGB{0xFF, 0, 0})
		}
	}},
	{"insertBlanks shift off screen", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{cols: 5, rows: 10, scrollback: 5000})
		for _, c := range "  ABC" {
			_ = c
			t.gtPrint(c)
		}
		t.setCursorPos(1, 3)
		// t.clearDirty()
		t.insertBlanks(2)
		// try testing.expect(t.isDirty(.{ .active = .{ .x = 0, .y = 0 } }))
		t.gtPrint('X')
		{
			str := t.plain()
			equal(tt, str, "  X A")
		}
	}},
	{"insertBlanks split multi-cell character", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{cols: 5, rows: 10, scrollback: 5000})
		for _, c := range "123" {
			_ = c
			t.gtPrint(c)
		}
		t.gtPrint('橋')
		t.setCursorPos(1, 1)
		// t.clearDirty()
		t.insertBlanks(1)
		// try testing.expect(t.isDirty(.{ .active = .{ .x = 0, .y = 0 } }))
		{
			str := t.plain()
			equal(tt, str, " 123")
		}
	}},
	{"insertBlanks inside left/right scroll region", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{cols: 10, rows: 10, scrollback: 5000})
		t.left = 2
		t.right = 4
		t.setCursorPos(1, 3)
		for _, c := range "ABC" {
			_ = c
			t.gtPrint(c)
		}
		t.setCursorPos(1, 3)
		// t.clearDirty()
		t.insertBlanks(2)
		// try testing.expect(t.isDirty(.{ .active = .{ .x = 0, .y = 0 } }))
		t.gtPrint('X')
		{
			str := t.plain()
			equal(tt, str, "  X A")
		}
	}},
	{"insertBlanks outside left/right scroll region", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{cols: 6, rows: 10, scrollback: 5000})
		t.setCursorPos(1, 4)
		for _, c := range "ABC" {
			_ = c
			t.gtPrint(c)
		}
		t.left = 2
		t.right = 4
		check(tt, t.scr.cur.pending)
		// t.clearDirty()
		t.insertBlanks(2)
		// try testing.expect(!t.isDirty(.{ .active = .{ .x = 0, .y = 0 } }))
		check(tt, !t.scr.cur.pending)
		t.gtPrint('X')
		{
			str := t.plain()
			equal(tt, str, "   ABX")
		}
	}},
	{"insertBlanks left/right scroll region large count", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{cols: 10, rows: 10, scrollback: 5000})
		t.modes[modeOrigin] = true
		t.modes[modeMargins] = true
		t.gtSideMargins(3, 5)
		t.setCursorPos(1, 1)
		// t.clearDirty()
		t.insertBlanks(140)
		// try testing.expect(t.isDirty(.{ .active = .{ .x = 0, .y = 0 } }))
		t.gtPrint('X')
		{
			str := t.plain()
			equal(tt, str, "  X")
		}
	}},
	{"insertBlanks deleting graphemes", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{rows: 5, cols: 5, scrollback: 5000})
		t.modes[modeGraphemes] = true
		t.gtString("ABC")
		t.gtPrint(0x1F468)
		t.gtPrint(0x200D)
		t.gtPrint(0x1F469)
		t.gtPrint(0x200D)
		t.gtPrint(0x1F467)
		// try testing.expectEqual(@as(usize, 1), page.graphemeCount())
		t.setCursorPos(1, 1)
		// t.clearDirty()
		t.insertBlanks(4)
		// try testing.expect(t.isDirty(.{ .active = .{ .x = 0, .y = 0 } }))
		{
			str := t.plain()
			equal(tt, str, "    A")
		}
		// try testing.expectEqual(@as(usize, 0), page.graphemeCount())
	}},
	{"insertBlanks shift graphemes", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{rows: 5, cols: 5, scrollback: 5000})
		t.modes[modeGraphemes] = true
		t.gtString("A")
		t.gtPrint(0x1F468)
		t.gtPrint(0x200D)
		t.gtPrint(0x1F469)
		t.gtPrint(0x200D)
		t.gtPrint(0x1F467)
		// try testing.expectEqual(@as(usize, 1), page.graphemeCount())
		t.setCursorPos(1, 1)
		// t.clearDirty()
		t.insertBlanks(1)
		// try testing.expect(t.isDirty(.{ .active = .{ .x = 0, .y = 0 } }))
		{
			str := t.plain()
			equal(tt, str, " A👨‍👩‍👧")
		}
		// try testing.expectEqual(@as(usize, 1), page.graphemeCount())
	}},
	{"insertBlanks split multi-cell character from tail", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{cols: 5, rows: 10, scrollback: 5000})
		t.gtString("橋123")
		t.setCursorPos(1, 2)
		t.insertBlanks(1)
		{
			str := t.plain()
			equal(tt, str, "   12")
		}
	}},
	{"insertBlanks shifts hyperlinks", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{cols: 10, rows: 2, scrollback: 5000})
		t.gtLink("http://example.com", "")
		t.gtString("ABC")
		t.setCursorPos(1, 1)
		t.insertBlanks(2)
		{
			str := t.plain()
			equal(tt, str, "  ABC")
		}
		for _, x := range upTo(2, 5) {
			_ = x
			list_cell := t.cellAt("screen", x, 0)
			_ = list_cell
			row := list_cell.row
			_ = row
			check(tt, row.hyperlink())
			cell := list_cell.cell
			_ = cell
			check(tt, cell.hyperlink())
			id := cell.linkID()
			_ = id
			equal(tt, id, 1)
		}
		for _, x := range upTo(0, 2) {
			_ = x
			list_cell := t.cellAt("screen", x, 0)
			_ = list_cell
			cell := list_cell.cell
			_ = cell
			check(tt, !cell.hyperlink())
			id := cell.linkID()
			_ = id
			check(tt, id == 0)
		}
	}},
	{"insertBlanks pushes hyperlink off end completely", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{cols: 3, rows: 2, scrollback: 5000})
		t.gtLink("http://example.com", "")
		t.gtString("ABC")
		t.setCursorPos(1, 1)
		t.insertBlanks(3)
		{
			str := t.plain()
			equal(tt, str, "")
		}
		for _, x := range upTo(0, 3) {
			_ = x
			list_cell := t.cellAt("screen", x, 0)
			_ = list_cell
			row := list_cell.row
			_ = row
			check(tt, !row.hyperlink())
			cell := list_cell.cell
			_ = cell
			check(tt, !cell.hyperlink())
			id := cell.linkID()
			_ = id
			check(tt, id == 0)
		}
	}},
	{"insertBlanks wide char straddling right margin", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{cols: 10, rows: 5, scrollback: 5000})
		t.setCursorPos(1, 1)
		for _, c := range "ABCD" {
			_ = c
			t.gtPrint(c)
		}
		t.gtPrint('橋')
		t.right = 4
		t.setCursorPos(1, 3)
		t.insertBlanks(1)
		{
			str := t.plain()
			equal(tt, str, "AB CD")
		}
	}},
	{"insertBlanks wide char spacer_tail orphaned beyond right margin", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{cols: 10, rows: 5, scrollback: 5000})
		for range upTo(0, 5) {
			t.gtPrint(0x4E2D)
		}
		t.modes[modeMargins] = true
		t.gtSideMargins(1, 9)
		t.gtPrint('a')
		t.insertBlanks(8)
		{
			str := t.plain()
			equal(tt, str, "a")
		}
	}},
	{"insert mode with space", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{cols: 10, rows: 2, scrollback: 5000})
		for _, c := range "hello" {
			_ = c
			t.gtPrint(c)
		}
		t.setCursorPos(1, 2)
		t.modes[modeInsert] = true
		t.gtPrint('X')
		{
			str := t.plain()
			equal(tt, str, "hXello")
		}
	}},
	{"insert mode doesn't wrap pushed characters", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{cols: 5, rows: 2, scrollback: 5000})
		for _, c := range "hello" {
			_ = c
			t.gtPrint(c)
		}
		t.setCursorPos(1, 2)
		t.modes[modeInsert] = true
		t.gtPrint('X')
		{
			str := t.plain()
			equal(tt, str, "hXell")
		}
	}},
	{"insert mode does nothing at the end of the line", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{cols: 5, rows: 2, scrollback: 5000})
		for _, c := range "hello" {
			_ = c
			t.gtPrint(c)
		}
		t.modes[modeInsert] = true
		t.gtPrint('X')
		{
			str := t.plain()
			equal(tt, str, "hello\nX")
		}
	}},
	{"insert mode with wide characters", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{cols: 5, rows: 2, scrollback: 5000})
		for _, c := range "hello" {
			_ = c
			t.gtPrint(c)
		}
		t.setCursorPos(1, 2)
		t.modes[modeInsert] = true
		t.gtPrint('😀')
		{
			str := t.plain()
			equal(tt, str, "h😀el")
		}
	}},
	{"insert mode with wide characters at end", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{cols: 5, rows: 2, scrollback: 5000})
		for _, c := range "well" {
			_ = c
			t.gtPrint(c)
		}
		t.modes[modeInsert] = true
		t.gtPrint('😀')
		{
			str := t.plain()
			equal(tt, str, "well\n😀")
		}
	}},
	{"insert mode pushing off wide character", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{cols: 5, rows: 2, scrollback: 5000})
		for _, c := range "123" {
			_ = c
			t.gtPrint(c)
		}
		t.gtPrint('😀')
		t.modes[modeInsert] = true
		t.setCursorPos(1, 1)
		t.gtPrint('X')
		{
			str := t.plain()
			equal(tt, str, "X123")
		}
	}},
	{"deleteChars", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{rows: 5, cols: 5, scrollback: 5000})
		for _, c := range "ABCDE" {
			_ = c
			t.gtPrint(c)
		}
		t.setCursorPos(1, 2)
		// t.clearDirty()
		t.deleteChars(2)
		// try testing.expect(t.isDirty(.{ .active = .{ .x = 0, .y = 0 } }))
		{
			str := t.plain()
			equal(tt, str, "ADE")
		}
	}},
	{"deleteChars zero count", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{rows: 5, cols: 5, scrollback: 5000})
		for _, c := range "ABCDE" {
			_ = c
			t.gtPrint(c)
		}
		t.setCursorPos(1, 2)
		// t.clearDirty()
		t.deleteChars(0)
		// try testing.expect(!t.isDirty(.{ .active = .{ .x = 0, .y = 0 } }))
		{
			str := t.plain()
			equal(tt, str, "ABCDE")
		}
	}},
	{"deleteChars more than half", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{rows: 5, cols: 5, scrollback: 5000})
		for _, c := range "ABCDE" {
			_ = c
			t.gtPrint(c)
		}
		t.setCursorPos(1, 2)
		// t.clearDirty()
		t.deleteChars(3)
		// try testing.expect(t.isDirty(.{ .active = .{ .x = 0, .y = 0 } }))
		{
			str := t.plain()
			equal(tt, str, "AE")
		}
	}},
	{"deleteChars more than line width", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{rows: 5, cols: 5, scrollback: 5000})
		for _, c := range "ABCDE" {
			_ = c
			t.gtPrint(c)
		}
		t.setCursorPos(1, 2)
		// t.clearDirty()
		t.deleteChars(10)
		// try testing.expect(t.isDirty(.{ .active = .{ .x = 0, .y = 0 } }))
		{
			str := t.plain()
			equal(tt, str, "A")
		}
	}},
	{"deleteChars should shift left", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{rows: 5, cols: 5, scrollback: 5000})
		for _, c := range "ABCDE" {
			_ = c
			t.gtPrint(c)
		}
		t.setCursorPos(1, 2)
		// t.clearDirty()
		t.deleteChars(1)
		// try testing.expect(t.isDirty(.{ .active = .{ .x = 0, .y = 0 } }))
		{
			str := t.plain()
			equal(tt, str, "ACDE")
		}
	}},
	{"deleteChars resets pending wrap", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{rows: 5, cols: 5, scrollback: 5000})
		for _, c := range "ABCDE" {
			_ = c
			t.gtPrint(c)
		}
		check(tt, t.scr.cur.pending)
		t.deleteChars(1)
		check(tt, !t.scr.cur.pending)
		t.gtPrint('X')
		{
			str := t.plain()
			equal(tt, str, "ABCDX")
		}
	}},
	{"deleteChars resets wrap", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{rows: 5, cols: 5, scrollback: 5000})
		for _, c := range "ABCDE123" {
			_ = c
			t.gtPrint(c)
		}
		{
			list_cell := t.cellAt("active", 0, 0)
			_ = list_cell
			row := list_cell.row
			_ = row
			check(tt, row.wrap())
		}
		t.setCursorPos(1, 1)
		t.deleteChars(1)
		{
			list_cell := t.cellAt("active", 0, 0)
			_ = list_cell
			row := list_cell.row
			_ = row
			check(tt, !row.wrap())
		}
		t.gtPrint('X')
		{
			str := t.plain()
			equal(tt, str, "XCDE\n123")
		}
	}},
	{"deleteChars simple operation", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{cols: 10, rows: 10, scrollback: 5000})
		t.gtString("ABC123")
		t.setCursorPos(1, 3)
		// t.clearDirty()
		t.deleteChars(2)
		// try testing.expect(t.isDirty(.{ .active = .{ .x = 0, .y = 0 } }))
		{
			str := t.plain()
			equal(tt, str, "AB23")
		}
	}},
	{"deleteChars preserves background sgr", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{cols: 10, rows: 10, scrollback: 5000})
		for _, c := range "ABC123" {
			_ = c
			t.gtPrint(c)
		}
		t.setCursorPos(1, 3)
		t.Write([]byte("\x1b[48;2;255;0;0m"))
		t.deleteChars(2)
		{
			str := t.plain()
			equal(tt, str, "AB23")
		}
		for _, x := range upTo(t.cols-2, t.cols) {
			_ = x
			list_cell := t.cellAt("active", x, 0)
			_ = list_cell
			check(tt, list_cell.cell.bgOnly())
			equal(tt, list_cell.cell.bgRGB(), RGB{0xFF, 0, 0})
		}
	}},
	{"deleteChars outside scroll region", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{cols: 6, rows: 10, scrollback: 5000})
		t.gtString("ABC123")
		t.left = 2
		t.right = 4
		check(tt, t.scr.cur.pending)
		// t.clearDirty()
		t.deleteChars(2)
		// try testing.expect(!t.isDirty(.{ .active = .{ .x = 0, .y = 0 } }))
		check(tt, t.scr.cur.pending)
		{
			str := t.plain()
			equal(tt, str, "ABC123")
		}
	}},
	{"deleteChars inside scroll region", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{cols: 6, rows: 10, scrollback: 5000})
		t.gtString("ABC123")
		t.left = 2
		t.right = 4
		t.setCursorPos(1, 4)
		// t.clearDirty()
		t.deleteChars(1)
		// try testing.expect(t.isDirty(.{ .active = .{ .x = 0, .y = 0 } }))
		{
			str := t.plain()
			equal(tt, str, "ABC2 3")
		}
	}},
	{"deleteChars split wide character from spacer tail", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{cols: 6, rows: 10, scrollback: 5000})
		t.gtString("A橋123")
		t.setCursorPos(1, 3)
		t.deleteChars(1)
		{
			str := t.plain()
			equal(tt, str, "A 123")
		}
	}},
	{"deleteChars split wide character from wide", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{cols: 6, rows: 10, scrollback: 5000})
		t.gtString("橋123")
		t.setCursorPos(1, 1)
		t.deleteChars(1)
		{
			list_cell := t.cellAt("screen", 0, 0)
			_ = list_cell
			cell := list_cell.cell
			_ = cell
			equal(tt, cell.cp(), 0)
			equal(tt, cell.wide(), Narrow)
		}
		{
			list_cell := t.cellAt("screen", 1, 0)
			_ = list_cell
			cell := list_cell.cell
			_ = cell
			equal(tt, cell.cp(), '1')
			equal(tt, cell.wide(), Narrow)
		}
	}},
	{"deleteChars split wide character from end", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{cols: 6, rows: 10, scrollback: 5000})
		t.gtString("A橋123")
		t.setCursorPos(1, 1)
		t.deleteChars(1)
		{
			list_cell := t.cellAt("screen", 0, 0)
			_ = list_cell
			cell := list_cell.cell
			_ = cell
			equal(tt, cell.cp(), 0x6A4B)
			equal(tt, cell.wide(), Wide)
		}
		{
			list_cell := t.cellAt("screen", 1, 0)
			_ = list_cell
			cell := list_cell.cell
			_ = cell
			equal(tt, cell.cp(), 0)
			equal(tt, cell.wide(), SpacerTail)
		}
	}},
	{"deleteChars with a spacer head at the end", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{cols: 5, rows: 10, scrollback: 5000})
		t.gtString("0123橋123")
		{
			list_cell := t.cellAt("screen", 4, 0)
			_ = list_cell
			row := list_cell.row
			_ = row
			cell := list_cell.cell
			_ = cell
			equal(tt, cell.wide(), SpacerHead)
			check(tt, row.wrap())
		}
		t.setCursorPos(1, 1)
		t.deleteChars(1)
		{
			list_cell := t.cellAt("screen", 3, 0)
			_ = list_cell
			cell := list_cell.cell
			_ = cell
			equal(tt, cell.cp(), 0)
			equal(tt, cell.wide(), Narrow)
		}
	}},
	{"deleteChars split wide character tail", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{rows: 5, cols: 5, scrollback: 5000})
		t.setCursorPos(1, t.cols-1)
		t.gtPrint(0x6A4B)
		t.carriageReturn()
		t.deleteChars(t.cols - 1)
		t.gtPrint('0')
		{
			str := t.plain()
			equal(tt, str, "0")
		}
	}},
	{"deleteChars wide char boundary conditions", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{rows: 1, cols: 8, scrollback: 5000})
		t.gtString("😀a😀b😀")
		{
			str := t.plain()
			equal(tt, str, "😀a😀b😀")
		}
		t.setCursorPos(1, 2)
		t.deleteChars(3)
		// t.screens.active.cursor.page_pin.node.page().assertIntegrity()
		{
			str := t.plain()
			equal(tt, str, "  b😀")
		}
	}},
	{"deleteChars wide char wrap boundary conditions", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{rows: 3, cols: 8, scrollback: 5000})
		t.gtString(".......😀abcde😀......")
		{
			str := t.plain()
			equal(tt, str, ".......\n😀abcde\n😀......")
			unwrapped := t.unwrapped()
			equal(tt, unwrapped, ".......😀abcde😀......")
		}
		t.setCursorPos(2, 2)
		// t.clearDirty()
		t.deleteChars(3)
		// t.screens.active.cursor.page_pin.node.page().assertIntegrity()
		// try testing.expect(t.isDirty(.{ .screen = .{ .x = 0, .y = 0 } }))
		// try testing.expect(t.isDirty(.{ .screen = .{ .x = 0, .y = 1 } }))
		// try testing.expect(!t.isDirty(.{ .screen = .{ .x = 0, .y = 2 } }))
		{
			str := t.plain()
			equal(tt, str, ".......\n cde\n😀......")
			unwrapped := t.unwrapped()
			equal(tt, unwrapped, ".......  cde\n😀......")
		}
	}},
	{"deleteChars wide char across right margin", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{rows: 3, cols: 8, scrollback: 5000})
		t.gtString("123456橋")
		t.modes[modeMargins] = true
		t.gtSideMargins(2, 7)
		{
			str := t.plain()
			equal(tt, str, "123456橋")
		}
		t.setCursorPos(1, 2)
		t.deleteChars(1)
		// t.screens.active.cursor.page_pin.node.page().assertIntegrity()
		{
			str := t.plain()
			equal(tt, str, "13456")
		}
	}},
	{"insertColumns", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{rows: 3, cols: 8, scrollback: 5000})
		t.gtString("abcdefg\nABCDEFG\nzyxwvut")
		t.setCursorPos(2, 2)
		t.insertColumns(2)
		equal(tt, t.scr.cur.x, 1)
		equal(tt, t.scr.cur.y, 1)
		{
			str := t.plain()
			equal(tt, str, "a  bcdef\nA  BCDEF\nz  yxwvu")
		}
	}},
	{"insertColumns with margins", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{rows: 4, cols: 8, scrollback: 5000})
		t.gtString("abcdefg\nABCDEFG\nzyxwvut\nZYXWVUT")
		t.modes[modeMargins] = true
		t.gtSideMargins(2, 5)
		t.gtMargins(2, 3)
		t.setCursorPos(2, 3)
		t.insertColumns(1)
		{
			str := t.plain()
			equal(tt, str, "abcdefg\nAB CDFG\nzy xwut\nZYXWVUT")
		}
	}},
	{"insertColumns outside scrolling region", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{rows: 4, cols: 8, scrollback: 5000})
		t.gtString("abcdefg\nABCDEFG")
		t.modes[modeMargins] = true
		t.gtSideMargins(2, 5)
		t.setCursorPos(1, 1)
		t.insertColumns(10)
		t.gtMargins(3, 4)
		t.setCursorPos(1, 3)
		t.insertColumns(10)
		{
			str := t.plain()
			equal(tt, str, "abcdefg\nABCDEFG")
		}
	}},
	{"deleteColumns", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{rows: 3, cols: 8, scrollback: 5000})
		t.gtString("abcdefg\nABCDEFG\nzyxwvut")
		t.setCursorPos(2, 2)
		t.deleteColumns(2)
		equal(tt, t.scr.cur.x, 1)
		equal(tt, t.scr.cur.y, 1)
		{
			str := t.plain()
			equal(tt, str, "adefg\nADEFG\nzwvut")
		}
	}},
	{"deleteColumns with margins", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{rows: 4, cols: 8, scrollback: 5000})
		t.gtString("abcdefg\nABCDEFG\nzyxwvut\nZYXWVUT")
		t.modes[modeMargins] = true
		t.gtSideMargins(2, 5)
		t.gtMargins(2, 3)
		t.setCursorPos(2, 3)
		t.deleteColumns(99)
		{
			str := t.plain()
			equal(tt, str, "abcdefg\nAB   FG\nzy   ut\nZYXWVUT")
		}
	}},
	{"backIndex moves cursor left", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{rows: 3, cols: 8, scrollback: 5000})
		t.setCursorPos(2, 5)
		t.backIndex()
		equal(tt, t.scr.cur.x, 3)
		equal(tt, t.scr.cur.y, 1)
		t.modes[modeMargins] = true
		t.gtSideMargins(3, 5)
		t.setCursorPos(1, 2)
		t.backIndex()
		equal(tt, t.scr.cur.x, 0)
		t.backIndex()
		equal(tt, t.scr.cur.x, 0)
	}},
	{"backIndex scrolls at left margin", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{rows: 5, cols: 8, scrollback: 5000})
		t.gtString(" abcde\n fghij\n klmno\n pqrst\n uvwxy")
		t.modes[modeMargins] = true
		t.gtSideMargins(3, 5)
		t.gtMargins(2, 4)
		t.setCursorPos(3, 3)
		t.backIndex()
		equal(tt, t.scr.cur.x, 2)
		equal(tt, t.scr.cur.y, 2)
		{
			str := t.plain()
			equal(tt, str, " abcde\n f ghj\n k lmo\n p qrt\n uvwxy")
		}
	}},
	{"forwardIndex moves cursor right", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{rows: 3, cols: 8, scrollback: 5000})
		t.setCursorPos(2, 5)
		t.forwardIndex()
		equal(tt, t.scr.cur.x, 5)
		equal(tt, t.scr.cur.y, 1)
		t.modes[modeMargins] = true
		t.gtSideMargins(3, 5)
		t.setCursorPos(1, 7)
		t.forwardIndex()
		equal(tt, t.scr.cur.x, 7)
		t.forwardIndex()
		equal(tt, t.scr.cur.x, 7)
	}},
	{"forwardIndex scrolls at right margin", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{rows: 5, cols: 8, scrollback: 5000})
		t.gtString(" abcde\n fghij\n klmno\n pqrst\n uvwxy")
		t.modes[modeMargins] = true
		t.gtSideMargins(3, 5)
		t.gtMargins(2, 4)
		t.setCursorPos(3, 5)
		t.forwardIndex()
		equal(tt, t.scr.cur.x, 4)
		equal(tt, t.scr.cur.y, 2)
		{
			str := t.plain()
			equal(tt, str, " abcde\n fhi j\n kmn o\n prs t\n uvwxy")
		}
	}},
	{"forwardIndex scrolls whole screen at right edge", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{rows: 2, cols: 4, scrollback: 5000})
		t.gtString("abcd")
		check(tt, t.scr.cur.pending)
		t.forwardIndex()
		check(tt, !t.scr.cur.pending)
		equal(tt, t.scr.cur.x, 3)
		{
			str := t.plain()
			equal(tt, str, "bcd")
		}
	}},
	{"saveCursor position", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{cols: 10, rows: 5, scrollback: 5000})
		t.setCursorPos(1, 5)
		t.gtPrint('A')
		t.saveCursor()
		t.setCursorPos(1, 1)
		t.gtPrint('B')
		t.restoreCursor()
		t.gtPrint('X')
		{
			str := t.plain()
			equal(tt, str, "B   AX")
		}
	}},
	{"saveCursor pending wrap state", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{rows: 5, cols: 5, scrollback: 5000})
		t.setCursorPos(1, 5)
		t.gtPrint('A')
		t.saveCursor()
		t.setCursorPos(1, 1)
		t.gtPrint('B')
		t.restoreCursor()
		t.gtPrint('X')
		{
			str := t.plain()
			equal(tt, str, "B   A\nX")
		}
	}},
	{"saveCursor origin mode", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{cols: 10, rows: 5, scrollback: 5000})
		t.modes[modeOrigin] = true
		t.saveCursor()
		t.modes[modeMargins] = true
		t.gtSideMargins(3, 5)
		t.gtMargins(2, 4)
		t.restoreCursor()
		t.gtPrint('X')
		{
			str := t.plain()
			equal(tt, str, "X")
		}
	}},
	{"saveCursor resize", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{cols: 10, rows: 5, scrollback: 5000})
		t.setCursorPos(1, 10)
		t.saveCursor()
		t.Resize(5, 5, 0, 0)
		t.restoreCursor()
		t.gtPrint('X')
		{
			str := t.plain()
			equal(tt, str, "    X")
		}
	}},
	{"saveCursor protected pen", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{cols: 10, rows: 5, scrollback: 5000})
		t.gtProtect("iso")
		check(tt, t.protected())
		t.setCursorPos(1, 10)
		t.saveCursor()
		t.gtProtect("off")
		check(tt, !t.protected())
		t.restoreCursor()
		check(tt, t.protected())
	}},
	{"setProtectedMode", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{cols: 3, rows: 3, scrollback: 5000})
		check(tt, !t.protected())
		t.gtProtect("off")
		check(tt, !t.protected())
		t.gtProtect("iso")
		check(tt, t.protected())
		t.gtProtect("dec")
		check(tt, t.protected())
		t.gtProtect("off")
		check(tt, !t.protected())
	}},
	{"eraseLine simple erase right", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{rows: 5, cols: 5, scrollback: 5000})
		for _, c := range "ABCDE" {
			_ = c
			t.gtPrint(c)
		}
		t.setCursorPos(1, 3)
		// t.clearDirty()
		t.eraseLine(eraseRight, false)
		// try testing.expect(t.isDirty(.{ .active = .{ .x = 0, .y = 0 } }))
		{
			str := t.plain()
			equal(tt, str, "AB")
		}
	}},
	{"eraseLine resets pending wrap", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{rows: 5, cols: 5, scrollback: 5000})
		for _, c := range "ABCDE" {
			_ = c
			t.gtPrint(c)
		}
		check(tt, t.scr.cur.pending)
		t.eraseLine(eraseRight, false)
		check(tt, !t.scr.cur.pending)
		t.gtPrint('B')
		{
			str := t.plain()
			equal(tt, str, "ABCDB")
		}
	}},
	{"eraseLine resets wrap", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{rows: 5, cols: 5, scrollback: 5000})
		for _, c := range "ABCDE123" {
			_ = c
			t.gtPrint(c)
		}
		{
			list_cell := t.cellAt("active", 0, 0)
			_ = list_cell
			check(tt, list_cell.row.wrap())
		}
		t.setCursorPos(1, 1)
		t.eraseLine(eraseRight, false)
		{
			list_cell := t.cellAt("active", 0, 0)
			_ = list_cell
			check(tt, !list_cell.row.wrap())
		}
		t.gtPrint('X')
		{
			str := t.plain()
			equal(tt, str, "X\n123")
		}
	}},
	{"eraseLine right preserves background sgr", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{rows: 5, cols: 5, scrollback: 5000})
		for _, c := range "ABCDE" {
			_ = c
			t.gtPrint(c)
		}
		t.setCursorPos(1, 2)
		t.Write([]byte("\x1b[48;2;255;0;0m"))
		t.eraseLine(eraseRight, false)
		{
			str := t.plain()
			equal(tt, str, "A")
			for _, x := range upTo(1, 5) {
				_ = x
				list_cell := t.cellAt("active", x, 0)
				_ = list_cell
				check(tt, list_cell.cell.bgOnly())
				equal(tt, list_cell.cell.bgRGB(), RGB{0xFF, 0, 0})
			}
		}
	}},
	{"eraseLine right wide character", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{cols: 10, rows: 5, scrollback: 5000})
		for _, c := range "AB" {
			_ = c
			t.gtPrint(c)
		}
		t.gtPrint('橋')
		for _, c := range "DE" {
			_ = c
			t.gtPrint(c)
		}
		t.setCursorPos(1, 4)
		// t.clearDirty()
		t.eraseLine(eraseRight, false)
		// try testing.expect(t.isDirty(.{ .active = .{ .x = 0, .y = 0 } }))
		{
			str := t.plain()
			equal(tt, str, "AB")
		}
	}},
	{"eraseLine right protected attributes respected with iso", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{rows: 5, cols: 5, scrollback: 5000})
		t.gtProtect("iso")
		for _, c := range "ABC" {
			_ = c
			t.gtPrint(c)
		}
		t.setCursorPos(1, 1)
		// t.clearDirty()
		t.eraseLine(eraseRight, false)
		// try testing.expect(t.isDirty(.{ .active = .{ .x = 0, .y = 0 } }))
		{
			str := t.plain()
			equal(tt, str, "ABC")
		}
	}},
	{"eraseLine right protected attributes ignored with dec most recent", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{rows: 5, cols: 5, scrollback: 5000})
		t.gtProtect("iso")
		for _, c := range "ABC" {
			_ = c
			t.gtPrint(c)
		}
		t.gtProtect("dec")
		t.gtProtect("off")
		t.setCursorPos(1, 2)
		// t.clearDirty()
		t.eraseLine(eraseRight, false)
		// try testing.expect(t.isDirty(.{ .active = .{ .x = 0, .y = 0 } }))
		{
			str := t.plain()
			equal(tt, str, "A")
		}
	}},
	{"eraseLine right protected attributes ignored with dec set", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{rows: 5, cols: 5, scrollback: 5000})
		t.gtProtect("dec")
		for _, c := range "ABC" {
			_ = c
			t.gtPrint(c)
		}
		t.setCursorPos(1, 2)
		// t.clearDirty()
		t.eraseLine(eraseRight, false)
		// try testing.expect(t.isDirty(.{ .active = .{ .x = 0, .y = 0 } }))
		{
			str := t.plain()
			equal(tt, str, "A")
		}
	}},
	{"eraseLine right protected requested", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{cols: 10, rows: 5, scrollback: 5000})
		for _, c := range "12345678" {
			_ = c
			t.gtPrint(c)
		}
		t.setCursorPos(t.scr.cur.y+1, 6)
		t.gtProtect("dec")
		t.gtPrint('X')
		t.setCursorPos(t.scr.cur.y+1, 4)
		// t.clearDirty()
		t.eraseLine(eraseRight, true)
		// try testing.expect(t.isDirty(.{ .active = .{ .x = 0, .y = 0 } }))
		{
			str := t.plain()
			equal(tt, str, "123  X")
		}
	}},
	{"eraseLine simple erase left", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{rows: 5, cols: 5, scrollback: 5000})
		for _, c := range "ABCDE" {
			_ = c
			t.gtPrint(c)
		}
		t.setCursorPos(1, 3)
		// t.clearDirty()
		t.eraseLine(eraseLeft, false)
		// try testing.expect(t.isDirty(.{ .active = .{ .x = 0, .y = 0 } }))
		{
			str := t.plain()
			equal(tt, str, "   DE")
		}
	}},
	{"eraseLine left resets wrap", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{rows: 5, cols: 5, scrollback: 5000})
		for _, c := range "ABCDE" {
			_ = c
			t.gtPrint(c)
		}
		check(tt, t.scr.cur.pending)
		// t.clearDirty()
		t.eraseLine(eraseLeft, false)
		// try testing.expect(t.isDirty(.{ .active = .{ .x = 0, .y = 0 } }))
		check(tt, !t.scr.cur.pending)
		t.gtPrint('B')
		{
			str := t.plain()
			equal(tt, str, "    B")
		}
	}},
	{"eraseLine left preserves background sgr", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{rows: 5, cols: 5, scrollback: 5000})
		for _, c := range "ABCDE" {
			_ = c
			t.gtPrint(c)
		}
		t.setCursorPos(1, 2)
		t.Write([]byte("\x1b[48;2;255;0;0m"))
		t.eraseLine(eraseLeft, false)
		{
			str := t.plain()
			equal(tt, str, "  CDE")
			for _, x := range upTo(0, 2) {
				_ = x
				list_cell := t.cellAt("active", x, 0)
				_ = list_cell
				check(tt, list_cell.cell.bgOnly())
				equal(tt, list_cell.cell.bgRGB(), RGB{0xFF, 0, 0})
			}
		}
	}},
	{"eraseLine left wide character", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{cols: 10, rows: 5, scrollback: 5000})
		for _, c := range "AB" {
			_ = c
			t.gtPrint(c)
		}
		t.gtPrint('橋')
		for _, c := range "DE" {
			_ = c
			t.gtPrint(c)
		}
		t.setCursorPos(1, 3)
		// t.clearDirty()
		t.eraseLine(eraseLeft, false)
		// try testing.expect(t.isDirty(.{ .active = .{ .x = 0, .y = 0 } }))
		{
			str := t.plain()
			equal(tt, str, "    DE")
		}
	}},
	{"eraseLine left protected attributes respected with iso", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{rows: 5, cols: 5, scrollback: 5000})
		t.gtProtect("iso")
		for _, c := range "ABC" {
			_ = c
			t.gtPrint(c)
		}
		t.setCursorPos(1, 1)
		// t.clearDirty()
		t.eraseLine(eraseLeft, false)
		// try testing.expect(t.isDirty(.{ .active = .{ .x = 0, .y = 0 } }))
		{
			str := t.plain()
			equal(tt, str, "ABC")
		}
	}},
	{"eraseLine left protected attributes ignored with dec most recent", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{rows: 5, cols: 5, scrollback: 5000})
		t.gtProtect("iso")
		for _, c := range "ABC" {
			_ = c
			t.gtPrint(c)
		}
		t.gtProtect("dec")
		t.gtProtect("off")
		t.setCursorPos(1, 2)
		// t.clearDirty()
		t.eraseLine(eraseLeft, false)
		// try testing.expect(t.isDirty(.{ .active = .{ .x = 0, .y = 0 } }))
		{
			str := t.plain()
			equal(tt, str, "  C")
		}
	}},
	{"eraseLine left protected attributes ignored with dec set", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{rows: 5, cols: 5, scrollback: 5000})
		t.gtProtect("dec")
		for _, c := range "ABC" {
			_ = c
			t.gtPrint(c)
		}
		t.setCursorPos(1, 2)
		// t.clearDirty()
		t.eraseLine(eraseLeft, false)
		// try testing.expect(t.isDirty(.{ .active = .{ .x = 0, .y = 0 } }))
		{
			str := t.plain()
			equal(tt, str, "  C")
		}
	}},
	{"eraseLine left protected requested", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{cols: 10, rows: 5, scrollback: 5000})
		for _, c := range "123456789" {
			_ = c
			t.gtPrint(c)
		}
		t.setCursorPos(t.scr.cur.y+1, 6)
		t.gtProtect("dec")
		t.gtPrint('X')
		t.setCursorPos(t.scr.cur.y+1, 8)
		// t.clearDirty()
		t.eraseLine(eraseLeft, true)
		// try testing.expect(t.isDirty(.{ .active = .{ .x = 0, .y = 0 } }))
		{
			str := t.plain()
			equal(tt, str, "     X  9")
		}
	}},
	{"eraseLine complete preserves background sgr", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{rows: 5, cols: 5, scrollback: 5000})
		for _, c := range "ABCDE" {
			_ = c
			t.gtPrint(c)
		}
		t.setCursorPos(1, 2)
		t.Write([]byte("\x1b[48;2;255;0;0m"))
		t.eraseLine(eraseAll, false)
		{
			str := t.plain()
			equal(tt, str, "")
			for _, x := range upTo(0, 5) {
				_ = x
				list_cell := t.cellAt("active", x, 0)
				_ = list_cell
				check(tt, list_cell.cell.bgOnly())
				equal(tt, list_cell.cell.bgRGB(), RGB{0xFF, 0, 0})
			}
		}
	}},
	{"eraseLine complete resets wrap", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{rows: 5, cols: 5, scrollback: 5000})
		for _, c := range "ABCDE123" {
			_ = c
			t.gtPrint(c)
		}
		{
			list_cell := t.cellAt("active", 0, 0)
			_ = list_cell
			check(tt, list_cell.row.wrap())
		}
		t.setCursorPos(1, 1)
		t.eraseLine(eraseAll, false)
		{
			list_cell := t.cellAt("active", 0, 0)
			_ = list_cell
			check(tt, !list_cell.row.wrap())
		}
		t.gtPrint('X')
		t.Resize(10, 5, 0, 0)
		{
			str := t.plain()
			equal(tt, str, "X\n123")
		}
	}},
	{"eraseLine complete protected attributes respected with iso", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{rows: 5, cols: 5, scrollback: 5000})
		t.gtProtect("iso")
		for _, c := range "ABC" {
			_ = c
			t.gtPrint(c)
		}
		t.setCursorPos(1, 1)
		// t.clearDirty()
		t.eraseLine(eraseAll, false)
		// try testing.expect(t.isDirty(.{ .active = .{ .x = 0, .y = 0 } }))
		{
			str := t.plain()
			equal(tt, str, "ABC")
		}
	}},
	{"eraseLine complete protected attributes ignored with dec most recent", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{rows: 5, cols: 5, scrollback: 5000})
		t.gtProtect("iso")
		for _, c := range "ABC" {
			_ = c
			t.gtPrint(c)
		}
		t.gtProtect("dec")
		t.gtProtect("off")
		t.setCursorPos(1, 2)
		// t.clearDirty()
		t.eraseLine(eraseAll, false)
		// try testing.expect(t.isDirty(.{ .active = .{ .x = 0, .y = 0 } }))
		{
			str := t.plain()
			equal(tt, str, "")
		}
	}},
	{"eraseLine complete protected attributes ignored with dec set", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{rows: 5, cols: 5, scrollback: 5000})
		t.gtProtect("dec")
		for _, c := range "ABC" {
			_ = c
			t.gtPrint(c)
		}
		t.setCursorPos(1, 2)
		// t.clearDirty()
		t.eraseLine(eraseAll, false)
		// try testing.expect(t.isDirty(.{ .active = .{ .x = 0, .y = 0 } }))
		{
			str := t.plain()
			equal(tt, str, "")
		}
	}},
	{"eraseLine complete protected requested", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{cols: 10, rows: 5, scrollback: 5000})
		for _, c := range "123456789" {
			_ = c
			t.gtPrint(c)
		}
		t.setCursorPos(t.scr.cur.y+1, 6)
		t.gtProtect("dec")
		t.gtPrint('X')
		t.setCursorPos(t.scr.cur.y+1, 8)
		// t.clearDirty()
		t.eraseLine(eraseAll, true)
		// try testing.expect(t.isDirty(.{ .active = .{ .x = 0, .y = 0 } }))
		{
			str := t.plain()
			equal(tt, str, "     X")
		}
	}},
	{"tabClear single", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{cols: 30, rows: 5, scrollback: 5000})
		t.tab1()
		t.gtTabClear("current")
		// try testing.expect(!t.isDirty(.{ .active = .{ .x = 0, .y = 0 } }))
		t.setCursorPos(1, 1)
		t.tab1()
		equal(tt, t.scr.cur.x, 16)
	}},
	{"tabClear all", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{cols: 30, rows: 5, scrollback: 5000})
		t.gtTabClear("all")
		// try testing.expect(!t.isDirty(.{ .active = .{ .x = 0, .y = 0 } }))
		t.setCursorPos(1, 1)
		t.tab1()
		equal(tt, t.scr.cur.x, 29)
	}},
	{"printRepeat simple", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{rows: 5, cols: 5, scrollback: 5000})
		t.gtString("A")
		t.gtRepeat(1)
		// try testing.expect(t.isDirty(.{ .active = .{ .x = 0, .y = 0 } }))
		{
			str := t.plain()
			equal(tt, str, "AA")
		}
	}},
	{"printRepeat wrap", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{rows: 5, cols: 5, scrollback: 5000})
		t.gtString("    A")
		t.gtRepeat(1)
		// try testing.expect(t.isDirty(.{ .active = .{ .x = 0, .y = 0 } }))
		{
			str := t.plain()
			equal(tt, str, "    A\nA")
		}
	}},
	{"printRepeat no previous character", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{rows: 5, cols: 5, scrollback: 5000})
		t.gtRepeat(1)
		// try testing.expect(!t.isDirty(.{ .active = .{ .x = 0, .y = 0 } }))
		{
			str := t.plain()
			equal(tt, str, "")
		}
	}},
	{"printSlice simple ascii", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{cols: 10, rows: 3, scrollback: 5000})
		t.gtSlice(string([]rune{'h', 'e', 'l', 'l', 'o'}))
		equal(tt, t.scr.cur.x, 5)
		// not translated: try testing.expectEqual(@as(u21, 'o'), t.previous_char.?)
		// try testing.expect(t.isDirty(.{ .active = .{ .x = 0, .y = 0 } }))
		{
			str := t.plain()
			equal(tt, str, "hello")
		}
	}},
	{"printSlice charset single shift and repeat", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{cols: 10, rows: 2, scrollback: 5000})
		t.designate(0, '0', 0)
		t.designate(2, 'A', 0)
		t.gtInvoke("GL", 2, true)
		t.gtSlice(string([]rune{'#', 'q'}))
		// not translated: try testing.expectEqual(null, t.screens.active.charset.single_shift)
		t.gtRepeat(2)
		t.designate(0, 'B', 0)
		t.gtRepeat(2)
		str := t.plain()
		equal(tt, str, "£───qq")
	}},
	{"printSlice wraps and scrolls", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{cols: 5, rows: 2, scrollback: 5000})
		t.gtSlice(string([]rune{'a', 'b', 'c', 'd', 'e', 'f', 'g', 'h', 'i', 'j', 'k', 'l'}))
		{
			str := t.plain()
			equal(tt, str, "fghij\nkl")
		}
		equal(tt, t.scr.cur.x, 2)
		check(tt, !t.scr.cur.pending)
	}},
	{"printSlice pending wrap state", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{cols: 5, rows: 2, scrollback: 5000})
		t.gtSlice(string([]rune{'a', 'b', 'c', 'd', 'e'}))
		equal(tt, t.scr.cur.x, 4)
		check(tt, t.scr.cur.pending)
		{
			str := t.plain()
			equal(tt, str, "abcde")
		}
	}},
	{"eraseDisplay complete then wide char at right edge", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{rows: 5, cols: 5, scrollback: 5000})
		t.eraseDisplay(eraseAll, false)
		t.setCursorPos(1, 5)
		t.gtPrint(0x6F22)
		// try t.screens.active.cursor.page_pin.node.page().verifyIntegrity(alloc)
		t.eraseDisplay(eraseAll, false)
		// try t.screens.active.cursor.page_pin.node.page().verifyIntegrity(alloc)
		{
			list_cell := t.cellAt("active", 4, 0)
			_ = list_cell
			equal(tt, list_cell.cell.wide(), Narrow)
		}
		t.setCursorPos(1, 5)
		t.gtPrint(0x263A)
		t.gtPrint(0xFE0F)
		// try t.screens.active.cursor.page_pin.node.page().verifyIntegrity(alloc)
		t.eraseDisplay(eraseAll, false)
		// try t.screens.active.cursor.page_pin.node.page().verifyIntegrity(alloc)
	}},
	{"blank bit with colored blank cells", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{rows: 3, cols: 5, scrollback: 5000})
		t.eraseDisplay(eraseAll, false)
		check(tt, t.blankRow(0))
		t.Write([]byte("\x1b[48;2;255;0;0m"))
		t.setCursorPos(1, 2)
		t.eraseChars1(2)
		check(tt, !t.blankRow(0))
		t.setCursorPos(2, 1)
		t.eraseLine(eraseAll, false)
		check(tt, !t.blankRow(1))
		t.Write([]byte("\x1b[0m"))
		t.eraseLine(eraseAll, false)
		check(tt, t.blankRow(1))
		// try t.screens.active.cursor.page_pin.node.page().verifyIntegrity(alloc)
	}},
	{"blank bit moves with rows", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{rows: 5, cols: 5, scrollback: 5000})
		t.eraseDisplay(eraseAll, false)
		t.setCursorPos(3, 1)
		t.gtPrint('A')
		t.gtMargins(2, 4)
		t.setCursorPos(4, 1)
		t.index()
		check(tt, !t.blankRow(1))
		check(tt, t.blankRow(0))
		t.gtMargins(0, 0)
		t.setCursorPos(1, 1)
		t.insertLines(1)
		check(tt, !t.blankRow(2))
		t.deleteLines(1)
		check(tt, !t.blankRow(1))
		check(tt, t.blankRow(0))
		check(tt, t.blankRow(2))
		// try t.screens.active.cursor.page_pin.node.page().verifyIntegrity(alloc)
	}},
	{"protected erases on a blank row keep it blank", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{rows: 3, cols: 5, scrollback: 5000})
		t.eraseDisplay(eraseAll, false)
		t.gtProtect("iso")
		t.gtProtect("off")
		t.setCursorPos(2, 3)
		t.eraseLine(eraseAll, false)
		t.eraseLine(eraseRight, true)
		t.eraseChars1(3)
		check(tt, t.blankRow(1))
		// try t.screens.active.cursor.page_pin.node.page().verifyIntegrity(alloc)
	}},
	{"eraseDisplay simple erase below", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{rows: 5, cols: 5, scrollback: 5000})
		for _, c := range "ABC" {
			_ = c
			t.gtPrint(c)
		}
		t.carriageReturn()
		t.gtLineFeed()
		for _, c := range "DEF" {
			_ = c
			t.gtPrint(c)
		}
		t.carriageReturn()
		t.gtLineFeed()
		for _, c := range "GHI" {
			_ = c
			t.gtPrint(c)
		}
		t.setCursorPos(2, 2)
		// t.clearDirty()
		t.eraseDisplay(eraseRight, false)
		// try testing.expect(!t.isDirty(.{ .active = .{ .x = 0, .y = 0 } }))
		// try testing.expect(t.isDirty(.{ .active = .{ .x = 0, .y = 1 } }))
		// try testing.expect(t.isDirty(.{ .active = .{ .x = 0, .y = 2 } }))
		{
			str := t.plain()
			equal(tt, str, "ABC\nD")
		}
	}},
	{"eraseDisplay erase below preserves SGR bg", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{rows: 5, cols: 5, scrollback: 5000})
		for _, c := range "ABC" {
			_ = c
			t.gtPrint(c)
		}
		t.carriageReturn()
		t.gtLineFeed()
		for _, c := range "DEF" {
			_ = c
			t.gtPrint(c)
		}
		t.carriageReturn()
		t.gtLineFeed()
		for _, c := range "GHI" {
			_ = c
			t.gtPrint(c)
		}
		t.setCursorPos(2, 2)
		t.Write([]byte("\x1b[48;2;255;0;0m"))
		t.eraseDisplay(eraseRight, false)
		{
			str := t.plain()
			equal(tt, str, "ABC\nD")
			for _, x := range upTo(1, 5) {
				_ = x
				list_cell := t.cellAt("active", x, 1)
				_ = list_cell
				check(tt, list_cell.cell.bgOnly())
				equal(tt, list_cell.cell.bgRGB(), RGB{0xFF, 0, 0})
			}
		}
	}},
	{"eraseDisplay below split multi-cell", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{rows: 5, cols: 5, scrollback: 5000})
		t.gtString("AB橋C")
		t.carriageReturn()
		t.gtLineFeed()
		t.gtString("DE橋F")
		t.carriageReturn()
		t.gtLineFeed()
		t.gtString("GH橋I")
		t.setCursorPos(2, 4)
		t.eraseDisplay(eraseRight, false)
		{
			str := t.plain()
			equal(tt, str, "AB橋C\nDE")
		}
	}},
	{"eraseDisplay below protected attributes respected with iso", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{rows: 5, cols: 5, scrollback: 5000})
		t.gtProtect("iso")
		for _, c := range "ABC" {
			_ = c
			t.gtPrint(c)
		}
		t.carriageReturn()
		t.gtLineFeed()
		for _, c := range "DEF" {
			_ = c
			t.gtPrint(c)
		}
		t.carriageReturn()
		t.gtLineFeed()
		for _, c := range "GHI" {
			_ = c
			t.gtPrint(c)
		}
		t.setCursorPos(2, 2)
		t.eraseDisplay(eraseRight, false)
		{
			str := t.plain()
			equal(tt, str, "ABC\nDEF\nGHI")
		}
	}},
	{"eraseDisplay below protected attributes ignored with dec most recent", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{rows: 5, cols: 5, scrollback: 5000})
		t.gtProtect("iso")
		for _, c := range "ABC" {
			_ = c
			t.gtPrint(c)
		}
		t.carriageReturn()
		t.gtLineFeed()
		for _, c := range "DEF" {
			_ = c
			t.gtPrint(c)
		}
		t.carriageReturn()
		t.gtLineFeed()
		for _, c := range "GHI" {
			_ = c
			t.gtPrint(c)
		}
		t.gtProtect("dec")
		t.gtProtect("off")
		t.setCursorPos(2, 2)
		t.eraseDisplay(eraseRight, false)
		{
			str := t.plain()
			equal(tt, str, "ABC\nD")
		}
	}},
	{"eraseDisplay below protected attributes ignored with dec set", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{rows: 5, cols: 5, scrollback: 5000})
		t.gtProtect("dec")
		for _, c := range "ABC" {
			_ = c
			t.gtPrint(c)
		}
		t.carriageReturn()
		t.gtLineFeed()
		for _, c := range "DEF" {
			_ = c
			t.gtPrint(c)
		}
		t.carriageReturn()
		t.gtLineFeed()
		for _, c := range "GHI" {
			_ = c
			t.gtPrint(c)
		}
		t.setCursorPos(2, 2)
		t.eraseDisplay(eraseRight, false)
		{
			str := t.plain()
			equal(tt, str, "ABC\nD")
		}
	}},
	{"eraseDisplay below protected attributes respected with force", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{rows: 5, cols: 5, scrollback: 5000})
		t.gtProtect("dec")
		for _, c := range "ABC" {
			_ = c
			t.gtPrint(c)
		}
		t.carriageReturn()
		t.gtLineFeed()
		for _, c := range "DEF" {
			_ = c
			t.gtPrint(c)
		}
		t.carriageReturn()
		t.gtLineFeed()
		for _, c := range "GHI" {
			_ = c
			t.gtPrint(c)
		}
		t.setCursorPos(2, 2)
		t.eraseDisplay(eraseRight, true)
		{
			str := t.plain()
			equal(tt, str, "ABC\nDEF\nGHI")
		}
	}},
	{"eraseDisplay simple erase above", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{rows: 5, cols: 5, scrollback: 5000})
		for _, c := range "ABC" {
			_ = c
			t.gtPrint(c)
		}
		t.carriageReturn()
		t.gtLineFeed()
		for _, c := range "DEF" {
			_ = c
			t.gtPrint(c)
		}
		t.carriageReturn()
		t.gtLineFeed()
		for _, c := range "GHI" {
			_ = c
			t.gtPrint(c)
		}
		t.setCursorPos(2, 2)
		// t.clearDirty()
		t.eraseDisplay(eraseLeft, false)
		// try testing.expect(t.isDirty(.{ .active = .{ .x = 0, .y = 0 } }))
		// try testing.expect(t.isDirty(.{ .active = .{ .x = 0, .y = 1 } }))
		// try testing.expect(!t.isDirty(.{ .active = .{ .x = 0, .y = 2 } }))
		{
			str := t.plain()
			equal(tt, str, "\n  F\nGHI")
		}
	}},
	{"eraseDisplay erase above preserves SGR bg", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{rows: 5, cols: 5, scrollback: 5000})
		for _, c := range "ABC" {
			_ = c
			t.gtPrint(c)
		}
		t.carriageReturn()
		t.gtLineFeed()
		for _, c := range "DEF" {
			_ = c
			t.gtPrint(c)
		}
		t.carriageReturn()
		t.gtLineFeed()
		for _, c := range "GHI" {
			_ = c
			t.gtPrint(c)
		}
		t.setCursorPos(2, 2)
		t.Write([]byte("\x1b[48;2;255;0;0m"))
		t.eraseDisplay(eraseLeft, false)
		{
			str := t.plain()
			equal(tt, str, "\n  F\nGHI")
			for _, x := range upTo(0, 2) {
				_ = x
				list_cell := t.cellAt("active", x, 1)
				_ = list_cell
				check(tt, list_cell.cell.bgOnly())
				equal(tt, list_cell.cell.bgRGB(), RGB{0xFF, 0, 0})
			}
		}
	}},
	{"eraseDisplay above split multi-cell", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{rows: 5, cols: 5, scrollback: 5000})
		t.gtString("AB橋C")
		t.carriageReturn()
		t.gtLineFeed()
		t.gtString("DE橋F")
		t.carriageReturn()
		t.gtLineFeed()
		t.gtString("GH橋I")
		t.setCursorPos(2, 3)
		t.eraseDisplay(eraseLeft, false)
		{
			str := t.plain()
			equal(tt, str, "\n    F\nGH橋I")
		}
	}},
	{"eraseDisplay above protected attributes respected with iso", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{rows: 5, cols: 5, scrollback: 5000})
		t.gtProtect("iso")
		for _, c := range "ABC" {
			_ = c
			t.gtPrint(c)
		}
		t.carriageReturn()
		t.gtLineFeed()
		for _, c := range "DEF" {
			_ = c
			t.gtPrint(c)
		}
		t.carriageReturn()
		t.gtLineFeed()
		for _, c := range "GHI" {
			_ = c
			t.gtPrint(c)
		}
		t.setCursorPos(2, 2)
		t.eraseDisplay(eraseLeft, false)
		{
			str := t.plain()
			equal(tt, str, "ABC\nDEF\nGHI")
		}
	}},
	{"eraseDisplay above protected attributes ignored with dec most recent", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{rows: 5, cols: 5, scrollback: 5000})
		t.gtProtect("iso")
		for _, c := range "ABC" {
			_ = c
			t.gtPrint(c)
		}
		t.carriageReturn()
		t.gtLineFeed()
		for _, c := range "DEF" {
			_ = c
			t.gtPrint(c)
		}
		t.carriageReturn()
		t.gtLineFeed()
		for _, c := range "GHI" {
			_ = c
			t.gtPrint(c)
		}
		t.gtProtect("dec")
		t.gtProtect("off")
		t.setCursorPos(2, 2)
		t.eraseDisplay(eraseLeft, false)
		{
			str := t.plain()
			equal(tt, str, "\n  F\nGHI")
		}
	}},
	{"eraseDisplay above protected attributes ignored with dec set", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{rows: 5, cols: 5, scrollback: 5000})
		t.gtProtect("dec")
		for _, c := range "ABC" {
			_ = c
			t.gtPrint(c)
		}
		t.carriageReturn()
		t.gtLineFeed()
		for _, c := range "DEF" {
			_ = c
			t.gtPrint(c)
		}
		t.carriageReturn()
		t.gtLineFeed()
		for _, c := range "GHI" {
			_ = c
			t.gtPrint(c)
		}
		t.setCursorPos(2, 2)
		t.eraseDisplay(eraseLeft, false)
		{
			str := t.plain()
			equal(tt, str, "\n  F\nGHI")
		}
	}},
	{"eraseDisplay above protected attributes respected with force", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{rows: 5, cols: 5, scrollback: 5000})
		t.gtProtect("dec")
		for _, c := range "ABC" {
			_ = c
			t.gtPrint(c)
		}
		t.carriageReturn()
		t.gtLineFeed()
		for _, c := range "DEF" {
			_ = c
			t.gtPrint(c)
		}
		t.carriageReturn()
		t.gtLineFeed()
		for _, c := range "GHI" {
			_ = c
			t.gtPrint(c)
		}
		t.setCursorPos(2, 2)
		t.eraseDisplay(eraseLeft, true)
		{
			str := t.plain()
			equal(tt, str, "ABC\nDEF\nGHI")
		}
	}},
	{"eraseDisplay protected complete", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{cols: 10, rows: 5, scrollback: 5000})
		t.gtPrint('A')
		t.carriageReturn()
		t.gtLineFeed()
		for _, c := range "123456789" {
			_ = c
			t.gtPrint(c)
		}
		t.setCursorPos(t.scr.cur.y+1, 6)
		t.gtProtect("dec")
		t.gtPrint('X')
		t.setCursorPos(t.scr.cur.y+1, 4)
		// t.clearDirty()
		t.eraseDisplay(eraseAll, true)
		for _, y := range upTo(0, t.rows) {
			_ = y
			// try testing.expect(t.isDirty(.{ .active = .{ .x = 0, .y = @intCast(y), } }))
		}
		{
			str := t.plain()
			equal(tt, str, "\n     X")
		}
	}},
	{"eraseDisplay protected below", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{cols: 10, rows: 5, scrollback: 5000})
		t.gtPrint('A')
		t.carriageReturn()
		t.gtLineFeed()
		for _, c := range "123456789" {
			_ = c
			t.gtPrint(c)
		}
		t.setCursorPos(t.scr.cur.y+1, 6)
		t.gtProtect("dec")
		t.gtPrint('X')
		t.setCursorPos(t.scr.cur.y+1, 4)
		t.eraseDisplay(eraseRight, true)
		{
			str := t.plain()
			equal(tt, str, "A\n123  X")
		}
	}},
	{"eraseDisplay scroll complete", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{cols: 10, rows: 5, scrollback: 5000})
		t.gtPrint('A')
		t.carriageReturn()
		t.gtLineFeed()
		t.eraseInDisplay(22, false)
		{
			str := t.plain()
			equal(tt, str, "")
		}
	}},
	{"eraseDisplay protected above", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{cols: 10, rows: 3, scrollback: 5000})
		t.gtPrint('A')
		t.carriageReturn()
		t.gtLineFeed()
		for _, c := range "123456789" {
			_ = c
			t.gtPrint(c)
		}
		t.setCursorPos(t.scr.cur.y+1, 6)
		t.gtProtect("dec")
		t.gtPrint('X')
		t.setCursorPos(t.scr.cur.y+1, 8)
		t.eraseDisplay(eraseLeft, true)
		{
			str := t.plain()
			equal(tt, str, "\n     X  9")
		}
	}},
	{"eraseDisplay complete preserves cursor", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{rows: 5, cols: 5, scrollback: 5000})
		t.Write([]byte("\x1b[1m"))
		t.gtString("AAAA")
		check(tt, t.styled())
		t.eraseDisplay(eraseAll, false)
		check(tt, t.styled())
	}},
	{"semantic prompt", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{cols: 10, rows: 5, scrollback: 5000})
		t.Write([]byte("\x1b]133;A\a"))
		for _, c := range "hello" {
			_ = c
			t.gtPrint(c)
		}
		equal(tt, t.scr.cur.y, 0)
		equal(tt, t.scr.cur.x, 5)
		{
			list_cell := t.cellAt("active", t.scr.cur.x-1, t.scr.cur.y)
			_ = list_cell
			cell := list_cell.cell
			_ = cell
			// not translated: try testing.expectEqual(.prompt, cell.semantic_content)
			row := list_cell.row
			_ = row
			equal(tt, row.semantic(), "prompt")
		}
		t.Write([]byte("\x1b]133;I\a"))
		t.carriageReturn()
		t.gtLineFeed()
		equal(tt, t.scr.cur.y, 1)
		equal(tt, t.scr.cur.x, 0)
		for _, c := range "world" {
			_ = c
			t.gtPrint(c)
		}
		{
			list_cell := t.cellAt("active", t.scr.cur.x-1, t.scr.cur.y)
			_ = list_cell
			cell := list_cell.cell
			_ = cell
			// not translated: try testing.expectEqual(.output, cell.semantic_content)
			row := list_cell.row
			_ = row
			equal(tt, row.semantic(), "none")
		}
	}},
	{"semantic prompt continuations", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{cols: 10, rows: 5, scrollback: 5000})
		t.Write([]byte("\x1b]133;A\a"))
		for _, c := range "hello" {
			_ = c
			t.gtPrint(c)
		}
		equal(tt, t.scr.cur.y, 0)
		equal(tt, t.scr.cur.x, 5)
		{
			list_cell := t.cellAt("active", t.scr.cur.x-1, t.scr.cur.y)
			_ = list_cell
			cell := list_cell.cell
			_ = cell
			// not translated: try testing.expectEqual(.prompt, cell.semantic_content)
			row := list_cell.row
			_ = row
			equal(tt, row.semantic(), "prompt")
		}
		t.carriageReturn()
		t.gtLineFeed()
		t.Write([]byte("\x1b]133;P;k=c\a"))
		equal(tt, t.scr.cur.y, 1)
		equal(tt, t.scr.cur.x, 0)
		for _, c := range "world" {
			_ = c
			t.gtPrint(c)
		}
		{
			list_cell := t.cellAt("active", t.scr.cur.x-1, t.scr.cur.y)
			_ = list_cell
			cell := list_cell.cell
			_ = cell
			// not translated: try testing.expectEqual(.prompt, cell.semantic_content)
			row := list_cell.row
			_ = row
			equal(tt, row.semantic(), "prompt_continuation")
		}
	}},
	{"index in prompt mode marks new row as prompt continuation", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{cols: 10, rows: 5, scrollback: 5000})
		t.Write([]byte("\x1b]133;P\a"))
		for _, c := range "hello" {
			_ = c
			t.gtPrint(c)
		}
		{
			list_cell := t.cellAt("active", 0, 0)
			_ = list_cell
			equal(tt, list_cell.row.semantic(), "prompt")
		}
		t.carriageReturn()
		t.gtLineFeed()
		{
			list_cell := t.cellAt("active", 0, 1)
			_ = list_cell
			equal(tt, list_cell.row.semantic(), "prompt_continuation")
		}
		// not translated: try testing.expectEqual(.prompt, t.screens.active.cursor.semantic_content)
	}},
	{"index in input mode does not mark new row as prompt", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{cols: 10, rows: 5, scrollback: 5000})
		t.Write([]byte("\x1b]133;P\a"))
		for _, c := range "$ " {
			_ = c
			t.gtPrint(c)
		}
		t.Write([]byte("\x1b]133;B\a"))
		for _, c := range "echo \\" {
			_ = c
			t.gtPrint(c)
		}
		t.carriageReturn()
		t.gtLineFeed()
		{
			list_cell := t.cellAt("active", 0, 1)
			_ = list_cell
			equal(tt, list_cell.row.semantic(), "prompt_continuation")
		}
		// not translated: try testing.expectEqual(.input, t.screens.active.cursor.semantic_content)
	}},
	{"index in output mode does not mark new row as prompt", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{cols: 10, rows: 5, scrollback: 5000})
		t.Write([]byte("\x1b]133;P\a"))
		for _, c := range "$ " {
			_ = c
			t.gtPrint(c)
		}
		t.Write([]byte("\x1b]133;B\a"))
		for _, c := range "ls" {
			_ = c
			t.gtPrint(c)
		}
		t.Write([]byte("\x1b]133;C\a"))
		t.carriageReturn()
		t.gtLineFeed()
		{
			list_cell := t.cellAt("active", 0, 1)
			_ = list_cell
			equal(tt, list_cell.row.semantic(), "none")
		}
	}},
	{"OSC133C at x=0 on prompt row clears prompt mark", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{cols: 10, rows: 5, scrollback: 5000})
		t.Write([]byte("\x1b]133;P\a"))
		for _, c := range "$ echo \\" {
			_ = c
			t.gtPrint(c)
		}
		t.carriageReturn()
		t.gtLineFeed()
		{
			list_cell := t.cellAt("active", 0, 1)
			_ = list_cell
			equal(tt, list_cell.row.semantic(), "prompt_continuation")
		}
		equal(tt, t.scr.cur.x, 0)
		t.Write([]byte("\x1b]133;C\a"))
		{
			list_cell := t.cellAt("active", 0, 1)
			_ = list_cell
			equal(tt, list_cell.row.semantic(), "none")
		}
	}},
	{"OSC133C at x>0 on prompt row does not clear prompt mark", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{cols: 10, rows: 5, scrollback: 5000})
		t.Write([]byte("\x1b]133;P\a"))
		for _, c := range "$ " {
			_ = c
			t.gtPrint(c)
		}
		t.carriageReturn()
		t.gtLineFeed()
		t.Write([]byte("\x1b]133;P;k=c\a"))
		for _, c := range "> " {
			_ = c
			t.gtPrint(c)
		}
		{
			list_cell := t.cellAt("active", 0, 1)
			_ = list_cell
			equal(tt, list_cell.row.semantic(), "prompt_continuation")
		}
		check(tt, t.scr.cur.x > 0)
		t.Write([]byte("\x1b]133;C\a"))
		{
			list_cell := t.cellAt("active", 0, 1)
			_ = list_cell
			equal(tt, list_cell.row.semantic(), "prompt_continuation")
		}
	}},
	{"multiple newlines in prompt mode marks all rows", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{cols: 10, rows: 5, scrollback: 5000})
		t.Write([]byte("\x1b]133;P\a"))
		for _, c := range "line1" {
			_ = c
			t.gtPrint(c)
		}
		t.carriageReturn()
		t.gtLineFeed()
		for _, c := range "line2" {
			_ = c
			t.gtPrint(c)
		}
		t.carriageReturn()
		t.gtLineFeed()
		for _, c := range "line3" {
			_ = c
			t.gtPrint(c)
		}
		{
			list_cell := t.cellAt("active", 0, 0)
			_ = list_cell
			equal(tt, list_cell.row.semantic(), "prompt")
		}
		{
			list_cell := t.cellAt("active", 0, 1)
			_ = list_cell
			equal(tt, list_cell.row.semantic(), "prompt_continuation")
		}
		{
			list_cell := t.cellAt("active", 0, 2)
			_ = list_cell
			equal(tt, list_cell.row.semantic(), "prompt_continuation")
		}
	}},
	{"cursorIsAtPrompt", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{cols: 10, rows: 3, scrollback: 5000})
		check(tt, !t.atPrompt())
		t.Write([]byte("\x1b]133;P\a"))
		check(tt, t.atPrompt())
		for _, c := range "$ " {
			_ = c
			t.gtPrint(c)
		}
		t.Write([]byte("\x1b]133;B\a"))
		check(tt, t.atPrompt())
		for _, c := range "ls" {
			_ = c
			t.gtPrint(c)
		}
		t.Write([]byte("\x1b]133;C\a"))
		check(tt, t.atPrompt())
		t.gtLineFeed()
		check(tt, !t.atPrompt())
		t.gtLineFeed()
		t.Write([]byte("\x1b]133;P\a"))
		check(tt, t.atPrompt())
	}},
	{"cursorIsAtPrompt alternate screen", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{cols: 3, rows: 2, scrollback: 5000})
		check(tt, !t.atPrompt())
		t.Write([]byte("\x1b]133;P\a"))
		check(tt, t.atPrompt())
		t.setMode(modeAltScreen1049, true)
		check(tt, !t.atPrompt())
		t.Write([]byte("\x1b]133;P\a"))
		check(tt, !t.atPrompt())
	}},
	{"fullReset with a non-empty saved cursor", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{cols: 80, rows: 80, scrollback: 5000})
		t.Write([]byte("\x1b[38;2;255;0;127m"))
		t.Write([]byte("\x1b[48;2;255;0;127m"))
		t.saveCursor()
		t.reset()
		{
			list_cell := t.cellAt("active", t.scr.cur.x, t.scr.cur.y)
			_ = list_cell
			cell := list_cell.cell
			_ = cell
			check(tt, !cell.styled())
		}
		// not translated: try testing.expectEqual(@as(style.Id, 0), t.screens.active.cursor.style_id)
	}},
	{"fullReset origin mode", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{cols: 10, rows: 10, scrollback: 5000})
		t.setCursorPos(3, 5)
		t.modes[modeOrigin] = true
		t.reset()
		equal(tt, t.scr.cur.y, 0)
		equal(tt, t.scr.cur.x, 0)
		check(tt, !t.modes[modeOrigin])
	}},
	{"softReset modes", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{cols: 10, rows: 10, scrollback: 5000})
		t.modes[modeInsert] = true
		t.modes[modeOrigin] = true
		t.modes[modeWrap] = false
		t.modes[modeReverseWrap] = true
		t.modes[modeCursorVisible] = false
		t.modes[modeCursorKeys] = true
		t.modes[modeKeypad] = true
		t.modes[modeBracketedPaste] = true
		t.softReset()
		check(tt, !t.modes[modeInsert])
		check(tt, !t.modes[modeOrigin])
		check(tt, t.modes[modeWrap])
		check(tt, !t.modes[modeReverseWrap])
		check(tt, t.modes[modeCursorVisible])
		check(tt, !t.modes[modeCursorKeys])
		check(tt, !t.modes[modeKeypad])
		check(tt, t.modes[modeBracketedPaste])
	}},
	{"softReset margins", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{cols: 10, rows: 10, scrollback: 5000})
		t.gtMargins(3, 4)
		t.modes[modeMargins] = true
		t.gtSideMargins(5, 6)
		t.softReset()
		check(tt, !t.modes[modeMargins])
		// not translated: try testing.expectEqual(ScrollingRegion{ .top = 0, .bottom = 9, .left = 0, .right = 9, }, t.scrolling_region)
	}},
	{"softReset keeps the cursor and screen", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{cols: 10, rows: 10, scrollback: 5000})
		t.gtString("hello")
		t.setCursorPos(6, 5)
		t.softReset()
		equal(tt, t.scr.cur.x, 4)
		equal(tt, t.scr.cur.y, 5)
		str := t.plain()
		equal(tt, str, "hello")
	}},
	{"softReset saved cursor", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{cols: 10, rows: 10, scrollback: 5000})
		t.setCursorPos(6, 5)
		t.Write([]byte("\x1b[1m"))
		t.saveCursor()
		t.softReset()
		t.restoreCursor()
		equal(tt, t.scr.cur.x, 0)
		equal(tt, t.scr.cur.y, 0)
		check(tt, !t.bold())
	}},
	{"softReset pen, protection, and charsets", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{cols: 10, rows: 10, scrollback: 5000})
		t.Write([]byte("\x1b[1m"))
		t.gtProtect("dec")
		t.designate(0, '0', 0)
		t.softReset()
		// not translated: try testing.expectEqual(@as(style.Id, 0), t.screens.active.cursor.style_id)
		check(tt, !t.protected())
		// not translated: try testing.expectEqual(charsets.Charset.utf8, t.screens.active.charset.charsets.get(.G0))
	}},
	{"softReset ends ISO protection for erase", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{cols: 10, rows: 10, scrollback: 5000})
		t.gtProtect("iso")
		t.gtPrint('A')
		t.gtProtect("off")
		t.softReset()
		t.eraseDisplay(eraseAll, false)
		{
			str := t.plain()
			equal(tt, str, "")
		}
	}},
	{"resize without scrollback pull", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{cols: 5, rows: 3, scrollback: 5000})
		t.opts.ConPTY = true
		t.reset()
		// not translated: try testing.expect(!t.flags.resize_pull_scrollback)
		t.gtString("1\n2\n3\n4\n5")
		t.Resize(5, 5, 0, 0)
		equal(tt, t.scr.cur.y, 2)
		{
			str := t.plain()
			equal(tt, str, "3\n4\n5")
		}
	}},
	{"resize reflow doesn't join a prompt onto the row above", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{cols: 12, rows: 5, scrollback: 5000})
		{
			t.Write([]byte("0123456789abcdef\r\x1b[K" + "\x1b]133;A;redraw=0\x07" + "$ " + "\x1b]133;B\x07" + "ls"))
		}
		t.Resize(20, 5, 0, 0)
		str := t.plain()
		equal(tt, str, "0123456789ab\n$ ls")
	}},
	{"OSC133P at x=0 keeps a wrapped prompt's wrap", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{cols: 12, rows: 5, scrollback: 5000})
		{
			t.Write([]byte("\x1b]133;A;redraw=0\x07" + "0123456789abcdef" + "\r\x1b]133;P;k=i\x07" + "cdef"))
		}
		t.Resize(20, 5, 0, 0)
		str := t.plain()
		equal(tt, str, "0123456789abcdef")
	}},
	{"resize with wraparound off", func(tt *testing.T) {
		cols := 4
		_ = cols
		rows := 2
		_ = rows
		t := newGhostty(tt, gtOpts{cols: cols, rows: rows, scrollback: 5000})
		t.modes[modeWrap] = false
		t.gtPrint('0')
		t.gtPrint('1')
		t.gtPrint('2')
		t.gtPrint('3')
		new_cols := 2
		_ = new_cols
		t.Resize(new_cols, rows, 0, 0)
		str := t.plain()
		equal(tt, str, "01")
	}},
	{"resize with wraparound on", func(tt *testing.T) {
		cols := 4
		_ = cols
		rows := 2
		_ = rows
		t := newGhostty(tt, gtOpts{cols: cols, rows: rows, scrollback: 5000})
		t.modes[modeWrap] = true
		t.gtPrint('0')
		t.gtPrint('1')
		t.gtPrint('2')
		t.gtPrint('3')
		new_cols := 2
		_ = new_cols
		t.Resize(new_cols, rows, 0, 0)
		str := t.plain()
		equal(tt, str, "01\n23")
	}},
	{"resize with reflow and saved cursor", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{cols: 2, rows: 3, scrollback: 5000})
		t.gtString("1A2B")
		t.setCursorPos(2, 2)
		{
			list_cell := t.cellAt("active", t.scr.cur.x, t.scr.cur.y)
			_ = list_cell
			cell := list_cell.cell
			_ = cell
			equal(tt, cell.cp(), 'B')
		}
		{
			str := t.plain()
			equal(tt, str, "1A\n2B")
		}
		t.saveCursor()
		t.Resize(5, 3, 0, 0)
		t.restoreCursor()
		{
			str := t.plain()
			equal(tt, str, "1A2B")
		}
		{
			list_cell := t.cellAt("active", t.scr.cur.x, t.scr.cur.y)
			_ = list_cell
			cell := list_cell.cell
			_ = cell
			equal(tt, cell.cp(), 'B')
		}
	}},
	{"resize with reflow and saved cursor pending wrap", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{cols: 2, rows: 3, scrollback: 5000})
		t.gtString("1A2B")
		{
			list_cell := t.cellAt("active", t.scr.cur.x, t.scr.cur.y)
			_ = list_cell
			cell := list_cell.cell
			_ = cell
			equal(tt, cell.cp(), 'B')
		}
		{
			str := t.plain()
			equal(tt, str, "1A\n2B")
		}
		t.saveCursor()
		t.Resize(5, 3, 0, 0)
		t.restoreCursor()
		{
			str := t.plain()
			equal(tt, str, "1A2B")
		}
		t.gtPrint('X')
		{
			str := t.plain()
			equal(tt, str, "1A2BX")
		}
	}},
	{"saved cursor survives repeated widening", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{cols: 4, rows: 5, scrollback: 5000})
		t.gtString("abc\nAAA|")
		t.saveCursor()
		t.Resize(5, 5, 0, 0)
		t.Resize(6, 5, 0, 0)
		t.restoreCursor()
		t.gtPrint('X')
		str := t.plain()
		equal(tt, str, "abc\nAAA|X")
	}},
	{"resize pending wrap live and saved cursors", func(tt *testing.T) {
		cases := []struct {
			text         string
			cols         int
			pending_wrap bool
			expected     string
		}{
			{text: "ABCD", cols: 6, pending_wrap: false, expected: "ABCDX"},
			{text: "ABCD", cols: 3, pending_wrap: false, expected: "ABC\nDX"},
			{text: "ABCD", cols: 2, pending_wrap: true, expected: "AB\nCD\nX"},
			{text: "ABCD", cols: 4, pending_wrap: true, expected: "ABCD\nX"},
			{text: "ABCDEFGH", cols: 6, pending_wrap: false, expected: "ABCDEF\nGHX"},
			{text: "AB界", cols: 6, pending_wrap: false, expected: "AB界X"},
			{text: "ABC", cols: 6, pending_wrap: false, expected: "ABCX"},
		}
		for _, cas := range cases {
			_ = cas
			for _, restore := range []bool{false, true} {
				_ = restore
				t := newGhostty(tt, gtOpts{cols: 4, rows: 5, scrollback: 5000})
				t.gtString(cas.text)
				if restore {
					t.saveCursor()
				}
				t.Resize(cas.cols, 6, 0, 0)
				if restore {
					t.restoreCursor()
				}
				equal(tt, t.scr.cur.pending, cas.pending_wrap)
				t.gtPrint('X')
				str := t.plain()
				equal(tt, str, cas.expected)
			}
		}
	}},
	{"DECCOLM resets pending wrap", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{rows: 5, cols: 5, scrollback: 5000})
		for _, c := range "ABCDE" {
			_ = c
			t.gtPrint(c)
		}
		check(tt, t.scr.cur.pending)
		t.modes[modeAllowColumns] = true
		t.setMode(modeColumns, false)
		check(tt, !t.scr.cur.pending)
	}},
	{"DECCOLM erases protected cells", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{rows: 5, cols: 5, scrollback: 5000})
		t.gtProtect("iso")
		for _, c := range "ABC" {
			_ = c
			t.gtPrint(c)
		}
		t.modes[modeAllowColumns] = true
		t.setMode(modeColumns, true)
		str := t.plain()
		equal(tt, str, "")
	}},
	{"DECCOLM preserves SGR bg", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{rows: 5, cols: 5, scrollback: 5000})
		t.Write([]byte("\x1b[48;2;255;0;0m"))
		t.modes[modeAllowColumns] = true
		t.setMode(modeColumns, false)
		{
			list_cell := t.cellAt("active", 0, 0)
			_ = list_cell
			check(tt, list_cell.cell.bgOnly())
			equal(tt, list_cell.cell.bgRGB(), RGB{0xFF, 0, 0})
		}
	}},
	{"DECCOLM resets scroll region", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{rows: 5, cols: 5, scrollback: 5000})
		t.modes[modeMargins] = true
		t.gtMargins(2, 3)
		t.gtSideMargins(3, 4)
		t.modes[modeOrigin] = true
		t.setCursorPos(1, 1)
		t.modes[modeAllowColumns] = true
		t.setMode(modeColumns, false)
		check(tt, t.modes[modeMargins])
		equal(tt, t.top, 0)
		equal(tt, t.bottom, 4)
		equal(tt, t.left, 0)
		equal(tt, t.right, 4)
		equal(tt, t.scr.cur.x, 0)
		equal(tt, t.scr.cur.y, 0)
	}},
	{"mode 47 alt screen plain", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{rows: 5, cols: 5, scrollback: 5000})
		t.gtString("1A")
		t.setMode(modeAltScreen47, true)
		equal(tt, t.screenKey(), "alternate")
		{
			str := t.plain()
			equal(tt, str, "")
		}
		t.gtString("2B")
		{
			str := t.plain()
			equal(tt, str, "  2B")
		}
		t.setMode(modeAltScreen47, false)
		equal(tt, t.screenKey(), "primary")
		{
			str := t.plain()
			equal(tt, str, "1A")
		}
		t.setMode(modeAltScreen47, true)
		equal(tt, t.screenKey(), "alternate")
		{
			str := t.plain()
			equal(tt, str, "  2B")
		}
	}},
	{"mode 47 copies cursor both directions", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{rows: 5, cols: 5, scrollback: 5000})
		t.Write([]byte("\x1b[38;2;255;0;127m"))
		t.setMode(modeAltScreen47, true)
		equal(tt, t.screenKey(), "alternate")
		{
			check(tt, t.styled())
			// try testing.expectEqual(@as(usize, 1), page.styles.count())
			// try testing.expect(page.styles.refCount(page.memory, t.screens.active.cursor.style_id) > 0)
		}
		t.Write([]byte("\x1b[38;2;0;255;0m"))
		t.setMode(modeAltScreen47, false)
		equal(tt, t.screenKey(), "primary")
		{
			check(tt, t.styled())
			// try testing.expectEqual(@as(usize, 1), page.styles.count())
			// try testing.expect(page.styles.refCount(page.memory, t.screens.active.cursor.style_id) > 0)
		}
	}},
	{"mode 1047 alt screen plain", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{rows: 5, cols: 5, scrollback: 5000})
		t.gtString("1A")
		t.setMode(modeAltScreen1047, true)
		equal(tt, t.screenKey(), "alternate")
		{
			str := t.plain()
			equal(tt, str, "")
		}
		t.gtString("2B")
		{
			str := t.plain()
			equal(tt, str, "  2B")
		}
		t.setMode(modeAltScreen1047, false)
		equal(tt, t.screenKey(), "primary")
		{
			str := t.plain()
			equal(tt, str, "1A")
		}
		t.setMode(modeAltScreen1047, true)
		equal(tt, t.screenKey(), "alternate")
		{
			str := t.plain()
			equal(tt, str, "")
		}
	}},
	{"mode 1047 copies cursor both directions", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{rows: 5, cols: 5, scrollback: 5000})
		t.Write([]byte("\x1b[38;2;255;0;127m"))
		t.setMode(modeAltScreen1047, true)
		equal(tt, t.screenKey(), "alternate")
		{
			check(tt, t.styled())
			// try testing.expectEqual(@as(usize, 1), page.styles.count())
			// try testing.expect(page.styles.refCount(page.memory, t.screens.active.cursor.style_id) > 0)
		}
		t.Write([]byte("\x1b[38;2;0;255;0m"))
		t.setMode(modeAltScreen1047, false)
		equal(tt, t.screenKey(), "primary")
		{
			check(tt, t.styled())
			// try testing.expectEqual(@as(usize, 1), page.styles.count())
			// try testing.expect(page.styles.refCount(page.memory, t.screens.active.cursor.style_id) > 0)
		}
	}},
	{"mode 1049 alt screen plain", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{rows: 5, cols: 5, scrollback: 5000})
		t.gtString("1A")
		t.setMode(modeAltScreen1049, true)
		equal(tt, t.screenKey(), "alternate")
		{
			str := t.plain()
			equal(tt, str, "")
		}
		t.gtString("2B")
		{
			str := t.plain()
			equal(tt, str, "  2B")
		}
		t.setMode(modeAltScreen1049, false)
		equal(tt, t.screenKey(), "primary")
		{
			str := t.plain()
			equal(tt, str, "1A")
		}
		t.gtString("C")
		{
			str := t.plain()
			equal(tt, str, "1AC")
		}
		t.setMode(modeAltScreen1049, true)
		equal(tt, t.screenKey(), "alternate")
		{
			str := t.plain()
			equal(tt, str, "")
		}
	}},
	{"mode 1049 enter resets pending wrap", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{rows: 5, cols: 5, scrollback: 5000})
		t.gtString("ABCDE")
		check(tt, t.scr.cur.pending)
		t.setMode(modeAltScreen1049, true)
		check(tt, !t.scr.cur.pending)
		t.setMode(modeAltScreen1049, false)
		check(tt, t.scr.cur.pending)
	}},
	{"mode 1049 erases again when already on the alt screen", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{rows: 5, cols: 5, scrollback: 5000})
		t.setMode(modeAltScreen1049, true)
		t.gtString("ABC")
		t.setMode(modeAltScreen1049, true)
		str := t.plain()
		equal(tt, str, "")
	}},
	{"eraseDisplay complete while a command runs does not scroll", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{cols: 10, rows: 15, scrollback: 5000})
		for range upTo(0, 10) {
			t.gtString("x")
			t.carriageReturn()
			t.gtLineFeed()
		}
		t.Write([]byte("\x1b]133;P\a"))
		t.gtString("$ ")
		t.Write([]byte("\x1b]133;B\a"))
		t.gtString("clear")
		t.carriageReturn()
		t.gtLineFeed()
		t.Write([]byte("\x1b]133;C\a"))
		t.eraseDisplay(eraseScrollback, false)
		t.setCursorPos(1, 1)
		t.eraseDisplay(eraseAll, false)
		// not translated: try testing.expectEqual(t.screens.active.pages.rows, t.screens.active.pages.total_rows)
		str := t.plain()
		equal(tt, str, "")
	}},
	{"eraseDisplay complete at input prompt copied from alt screen scrolls", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{cols: 10, rows: 15, scrollback: 5000})
		for range upTo(0, 10) {
			t.gtString("x")
			t.carriageReturn()
			t.gtLineFeed()
		}
		t.setMode(modeAltScreen1047, true)
		t.Write([]byte("\x1b]133;B\a"))
		t.setMode(modeAltScreen1047, false)
		equal(tt, t.screenKey(), "primary")
		t.gtString("echo hi")
		t.carriageReturn()
		t.gtLineFeed()
		t.gtString("more")
		t.setCursorPos(1, 1)
		t.eraseDisplay(eraseAll, false)
		// not translated: try testing.expect(t.screens.active.pages.total_rows > t.screens.active.pages.rows)
	}},
	{"insertLines preserves wrap of rows shifted together", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{rows: 4, cols: 3, scrollback: 5000})
		t.gtString("ABCDE")
		t.gtMargins(1, 3)
		t.setCursorPos(1, 1)
		t.insertLines(1)
		str := t.unwrapped()
		equal(tt, str, "\nABCDE")
	}},
	{"deleteLines preserves wrap of rows shifted together", func(tt *testing.T) {
		t := newGhostty(tt, gtOpts{rows: 4, cols: 3, scrollback: 5000})
		t.gtPrint('1')
		t.carriageReturn()
		t.gtLineFeed()
		t.gtString("ABCDE")
		t.gtMargins(1, 3)
		t.setCursorPos(1, 1)
		t.deleteLines(1)
		str := t.unwrapped()
		equal(tt, str, "ABCDE")
	}},
	{"insertLines and deleteLines clear a spacer head with its wrap", func(tt *testing.T) {
		for _, op := range []string{"\x1b[L", "\x1b[M"} {
			_ = op
			t := newGhostty(tt, gtOpts{cols: 5, rows: 4, scrollback: 5000})
			t.gtString("AAAA\U0001f600B")
			{
				list_cell := t.cellAt("active", 4, 0)
				_ = list_cell
				check(tt, list_cell.row.wrap())
				equal(tt, list_cell.cell.wide(), SpacerHead)
			}
			t.setCursorPos(2, 1)
			{
				t.Write([]byte(op))
			}
			list_cell := t.cellAt("active", 4, 0)
			_ = list_cell
			check(tt, !list_cell.row.wrap())
			equal(tt, list_cell.cell.wide(), Narrow)
		}
	}},
}
