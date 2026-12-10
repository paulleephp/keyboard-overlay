// Package settings holds user preferences, saved as JSON between launches.
package settings

import (
	"encoding/json"
	"os"
	"path/filepath"
	"slices"

	"github.com/paulleephp/keyboard-overlay/internal/keys"
)

// Scales are the sizes offered in the menu (1 = 100 %).
var Scales = []float64{0.5, 0.75, 1, 1.25, 1.5, 2}

// Position is the window's top-left corner on screen.
type Position struct {
	X int `json:"x"`
	Y int `json:"y"`
}

// Settings are the user's preferences.
type Settings struct {
	Scale       float64       `json:"scale"`
	Background  Background    `json:"background"`
	Sections    keys.Sections `json:"sections"`
	AlwaysOnTop bool          `json:"always_on_top"`
	Position    *Position     `json:"position,omitempty"` // nil until first moved
}

// Default is used on first launch and for anything missing from the file.
func Default() Settings {
	return Settings{
		Scale:       1,
		Background:  Black,
		Sections:    keys.AllSections(),
		AlwaysOnTop: true,
	}
}

// DefaultPath is where settings are stored, e.g.
// ~/Library/Application Support/keyboard-overlay/settings.json on macOS.
func DefaultPath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "keyboard-overlay", "settings.json"), nil
}

// Load reads settings from path, falling back to defaults for a missing or
// unreadable file and for any invalid value.
func Load(path string) Settings {
	s := Default()
	if data, err := os.ReadFile(path); err == nil {
		_ = json.Unmarshal(data, &s)
	}
	if !slices.Contains(Scales, s.Scale) {
		s.Scale = Default().Scale
	}
	if !slices.Contains(Backgrounds, s.Background) {
		s.Background = Default().Background
	}
	return s
}

// Save writes settings to path, creating its directory if needed.
func (s Settings) Save(path string) error {
	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o644)
}
