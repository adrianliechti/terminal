package vt

import (
	"slices"
	"sync/atomic"
	"unicode"
	"unicode/utf8"

	"github.com/adrianliechti/go-cli/termtext"
)

// widths caches the width in cells of each rune, in pages of 256.
var widths [(unicode.MaxRune + 1) >> 8]atomic.Pointer[[256]uint8]

// RuneWidth returns how many cells a rune takes on its own: 0 for one that
// combines with the character before.
func RuneWidth(r rune) int { return runeWidth(r) }

func runeWidth(r rune) int {
	if r < 0x100 {
		return 1 // (controls never get here)
	}
	if r > unicode.MaxRune {
		return 1
	}
	switch {
	case isRegional(r), r >= 0x1f3fb && r <= 0x1f3ff:
		return 2 // half a flag, a skin tone
	case r >= 0x600 && r <= 0x605, r == 0x6dd, r == 0x70f, r == 0x8e2, r == 0x110bd, r == 0x110cd:
		return 1 // signs that span the digits after them
	}
	page := widths[r>>8].Load()
	if page == nil {
		page = new([256]uint8)
		for i := range page {
			_, n := termtext.Next(string(r&^0xff | rune(i)))
			page[i] = uint8(n)
		}
		widths[r>>8].Store(page)
	}
	return int(page[r&0xff])
}

func isRegional(r rune) bool { return r >= 0x1f1e6 && r <= 0x1f1ff }

func isVariationBase(r rune) bool { return inRanges(variationBases[:], r) }

func inRanges(ranges [][2]rune, r rune) bool {
	_, ok := slices.BinarySearchFunc(ranges, r, func(e [2]rune, r rune) int {
		switch {
		case e[1] < r:
			return -1
		case e[0] > r:
			return 1
		}
		return 0
	})
	return ok
}

const (
	textSelector  = '\ufe0e'
	emojiSelector = '\ufe0f'
)

// alone reports whether r is one of the frequent characters that never join
// with another one of them: lines and blocks, Chinese and Japanese.
func alone(r rune) bool {
	return r >= 0x2500 && r < 0x25a0 || r >= 0x3041 && r < 0x3097 || r >= 0x30a1 && r < 0x3100 ||
		r >= 0x3400 && r < 0xa000 || r >= 0xff01 && r < 0xff9e
}

// joins reports whether r continues the grapheme cluster at the end of s.
func joins(s string, r rune) bool {
	if r < 0x80 {
		// Two marks of Unicode join with an ASCII character after them.
		// That cannot be told from a run of ASCII, so they do not here.
		return false
	}
	last, _ := utf8.DecodeLastRuneInString(s)
	if r >= 0x1f3fb && r <= 0x1f3ff && last != emojiSelector && !inRanges(modifierBases[:], last) {
		return false // a skin tone next to something without a skin
	}
	// Most characters start a cluster of their own. Only a few before them
	// (a Hangul leading consonant, a prepended mark) change that.
	if (last < 0x300 || alone(last)) && (r < 0x300 || alone(r)) {
		return false
	}
	s += string(r)
	for {
		n, _ := termtext.Next(s)
		if n == len(s) {
			return n > utf8.RuneLen(r)
		}
		s = s[n:]
	}
}

type widthEffect uint8

const (
	keepWidth widthEffect = iota
	makeWide
	makeNarrow
	dropRune
)

// joinEffect tells what a rune that joins a cluster ending in last does to
// the cluster's width. The rules are Ghostty's.
func joinEffect(last, r rune) widthEffect {
	switch r {
	case textSelector, emojiSelector:
		if !isVariationBase(last) {
			return dropRune
		}
		if r == emojiSelector {
			return makeWide
		}
		return makeNarrow
	}
	if runeWidth(r) == 0 || unicode.Is(unicode.M, r) || isJamoTail(r) {
		return keepWidth
	}
	return makeWide
}

// isJamoTail reports whether r is a Hangul vowel or trailing consonant,
// which share the cells of the leading one.
func isJamoTail(r rune) bool {
	return r >= 0x1160 && r <= 0x11ff || r >= 0xd7b0 && r <= 0xd7fb
}

// modifierBases are the emoji that can have a skin tone.
var modifierBases = [...][2]rune{
	{0x261d, 0x261d}, {0x26f9, 0x26f9}, {0x270a, 0x270d}, {0x1f385, 0x1f385}, {0x1f3c2, 0x1f3c4},
	{0x1f3c7, 0x1f3c7}, {0x1f3ca, 0x1f3cc}, {0x1f442, 0x1f443}, {0x1f446, 0x1f450}, {0x1f466, 0x1f478},
	{0x1f47c, 0x1f47c}, {0x1f481, 0x1f483}, {0x1f485, 0x1f487}, {0x1f48f, 0x1f48f}, {0x1f491, 0x1f491},
	{0x1f4aa, 0x1f4aa}, {0x1f574, 0x1f575}, {0x1f57a, 0x1f57a}, {0x1f590, 0x1f590}, {0x1f595, 0x1f596},
	{0x1f645, 0x1f647}, {0x1f64b, 0x1f64f}, {0x1f6a3, 0x1f6a3}, {0x1f6b4, 0x1f6b6}, {0x1f6c0, 0x1f6c0},
	{0x1f6cc, 0x1f6cc}, {0x1f90c, 0x1f90c}, {0x1f90f, 0x1f90f}, {0x1f918, 0x1f91f}, {0x1f926, 0x1f926},
	{0x1f930, 0x1f939}, {0x1f93c, 0x1f93e}, {0x1f977, 0x1f977}, {0x1f9b5, 0x1f9b6}, {0x1f9b8, 0x1f9b9},
	{0x1f9bb, 0x1f9bb}, {0x1f9cd, 0x1f9cf}, {0x1f9d1, 0x1f9dd}, {0x1fac3, 0x1fac5}, {0x1faf0, 0x1faf8},
}
