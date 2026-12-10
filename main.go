// Keyboard Overlay: an on-screen keyboard that lights up the keys you press.
package main

import (
	"log"

	"github.com/paulleephp/keyboard-overlay/internal/input"
	"github.com/paulleephp/keyboard-overlay/internal/overlay"
	"github.com/paulleephp/keyboard-overlay/internal/settings"
)

func main() {
	path, err := settings.DefaultPath()
	if err != nil {
		log.Fatal(err)
	}
	state := input.NewState()
	input.Start(state)
	if err := overlay.Run(state, settings.Load(path), path); err != nil {
		log.Fatal(err)
	}
}
