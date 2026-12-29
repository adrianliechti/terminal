// Package vt is a terminal emulator without a user interface. Feed the
// output of a program to Terminal.Write and draw its rows. Keys, mouse
// events and pasted text become the bytes the program expects.
//
// The behaviour follows xterm, with the extensions current programs use:
// the Kitty keyboard protocol, grapheme clusters (mode 2027), synchronized
// output, styled underlines, hyperlinks and shell integration marks. The
// tests are adopted from Ghostty and xterm.js.
//
// A Terminal is not safe for concurrent use.
package vt
