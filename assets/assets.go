// Package assets embeds the font and icon into the binary.
package assets

import _ "embed"

// KeyFont is Barlow Condensed Bold Italic (SIL Open Font License, see OFL.txt).
//
//go:embed BarlowCondensed-BoldItalic.ttf
var KeyFont []byte

// Icon is the 1024×1024 app icon.
//
//go:embed icon.png
var Icon []byte
