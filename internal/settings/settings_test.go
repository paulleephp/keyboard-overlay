package settings

import (
	"os"
	"path/filepath"
	"testing"
)

func TestMissingFileGivesDefaults(t *testing.T) {
	got := Load(filepath.Join(t.TempDir(), "missing.json"))
	if got != Default() {
		t.Errorf("got %+v, want defaults", got)
	}
}

func TestSaveThenLoadRoundTrips(t *testing.T) {
	path := filepath.Join(t.TempDir(), "nested", "settings.json")
	want := Default()
	want.Scale = 1.5
	want.Background = GreenScreen
	want.Sections.Arrows = false

	if err := want.Save(path); err != nil {
		t.Fatal(err)
	}
	got := Load(path)
	same := got.Scale == want.Scale && got.Background == want.Background
	if !same || got.Sections != want.Sections {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestInvalidValuesFallBackToDefaults(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	if err := os.WriteFile(path, []byte(`{"scale": 7, "background": "plaid"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	got := Load(path)
	if got.Scale != Default().Scale || got.Background != Default().Background {
		t.Errorf("got scale %v background %q, want defaults", got.Scale, got.Background)
	}
}

func TestCorruptFileGivesDefaults(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	if err := os.WriteFile(path, []byte("not json"), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := Load(path); got != Default() {
		t.Errorf("got %+v, want defaults", got)
	}
}
