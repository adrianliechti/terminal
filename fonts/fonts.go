// Package fonts has the fonts that come with the application: Cascadia Code,
// with the symbols of Powerline and Nerd Fonts. Cascadia Mono is the same
// without ligatures.
package fonts

import _ "embed"

//go:embed CascadiaCodeNF.ttf
var Regular []byte

//go:embed CascadiaCodeNFItalic.ttf
var Italic []byte
