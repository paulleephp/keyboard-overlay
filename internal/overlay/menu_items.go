package overlay

import (
	"fmt"
	"slices"

	"github.com/paulleephp/keyboard-overlay/internal/settings"
)

// menuItems lists the settings menu; each click changes g.settings.
func (g *Game) menuItems() []menuItem {
	s := &g.settings
	status := "Listening"
	if g.problem != "" {
		status = "Not capturing keys"
	}
	return []menuItem{
		{label: status},
		{
			label:  "Background: " + s.Background.Name(),
			action: func() { s.Background = next(settings.Backgrounds, s.Background) },
		},
		{
			label:  fmt.Sprintf("Size: %d%%", int(s.Scale*100)),
			action: func() { s.Scale = next(settings.Scales, s.Scale) },
		},
		toggle("Function row", &s.Sections.FunctionRow),
		toggle("Navigation keys", &s.Sections.Navigation),
		toggle("Arrow keys", &s.Sections.Arrows),
		toggle("Always on top", &s.AlwaysOnTop),
		{label: "Quit", action: func() { g.quit = true }},
	}
}

// toggle is a menu item that flips value.
func toggle(name string, value *bool) menuItem {
	state := "off"
	if *value {
		state = "on"
	}
	return menuItem{label: name + ": " + state, action: func() { *value = !*value }}
}

// next returns the item after current in list, wrapping around to the start.
func next[T comparable](list []T, current T) T {
	i := slices.Index(list, current) // -1 if missing, so we start at the first
	return list[(i+1)%len(list)]
}
