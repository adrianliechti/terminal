// Package fonts has the fonts that come with the application: Cascadia Mono,
// with the symbols of Powerline and Nerd Fonts.
package fonts

import _ "embed"

//go:embed CascadiaMonoNF.ttf
var Regular []byte

//go:embed CascadiaMonoNFItalic.ttf
var Italic []byte
