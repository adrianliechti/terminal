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

// runeWidth returns how many cells a rune takes on its own: 0 for one that
// combines with the character before.
func runeWidth(r rune) int {
	if r < 0x100 {
		return 1 // (controls never get here)
	}
	if r > unicode.MaxRune {
		return 1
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

func isVariationBase(r rune) bool {
	_, ok := slices.BinarySearchFunc(variationBases[:], r, func(e [2]rune, r rune) int {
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

// joins reports whether r continues the grapheme cluster at the end of s.
func joins(s string, r rune) bool {
	last, _ := utf8.DecodeLastRuneInString(s)
	// Most characters start a cluster of their own. Only a few before them
	// (a Hangul leading consonant, a prepended mark) change that.
	if last < 0x300 && (r < 0x300 || r >= 0x3000 && r < 0xa000 || r >= 0xac00 && r < 0xd7a4) {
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
