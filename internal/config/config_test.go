package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestDefaults(t *testing.T) {
	c := Defaults()
	if c.Language != "am" || c.Numerals != "arabic" || c.DateFormat != "text" {
		t.Errorf("unexpected defaults: %+v", c)
	}
	if !c.ShowQen || !c.ShowAmeteMihret || !c.ShowHolidays {
		t.Errorf("unexpected boolean defaults: %+v", c)
	}
	if c.WaybarText != "{month} {day}" {
		t.Errorf("WaybarText = %q", c.WaybarText)
	}
}

func TestLoadMissingReturnsDefaults(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	cfg, err := LoadFile(path)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if cfg != Defaults() {
		t.Errorf("got %+v, want defaults", cfg)
	}
}

func TestSaveLoadRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "nested", "config.json")
	cfg := Defaults()
	cfg.Language = "en"
	cfg.Numerals = "geez"
	cfg.DateFormat = "numeric"
	cfg.ShowQen = false
	cfg.ShowAmeteMihret = false
	cfg.Theme = "dark"
	cfg.ShowHolidays = false
	cfg.WaybarText = "{weekday} {day}"
	cfg.WaybarTooltip = "{iso}"
	cfg.Timezone = "Africa/Addis_Ababa"

	if err := SaveFile(path, cfg); err != nil {
		t.Fatal(err)
	}
	got, err := LoadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if got != cfg.Normalized() {
		t.Errorf("got %+v, want %+v", got, cfg.Normalized())
	}
}

func TestPartialConfigKeepsDefaults(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	if err := os.WriteFile(path, []byte(`{"language":"en"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg, err := LoadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Language != "en" {
		t.Errorf("Language = %q", cfg.Language)
	}
	if !cfg.ShowQen || !cfg.ShowAmeteMihret || cfg.WaybarText != "{month} {day}" {
		t.Errorf("defaults not preserved: %+v", cfg)
	}
}

func TestMalformedConfigFallsBack(t *testing.T) {
	path := filepath.Join(t.TempDir(), "config.json")
	if err := os.WriteFile(path, []byte(`{not json`), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg, err := LoadFile(path)
	if err == nil {
		t.Error("expected parse error")
	}
	if cfg != Defaults() {
		t.Errorf("got %+v, want defaults", cfg)
	}
}

func TestNormalized(t *testing.T) {
	c := Config{
		Language:   "xx",
		Numerals:   "xx",
		DateFormat: "bogus",
		Theme:      "bogus",
		WaybarText: " ",
	}
	got := c.Normalized()
	if got.Language != "am" || got.Numerals != "arabic" || got.DateFormat != "text" || got.Theme != "system" {
		t.Errorf("unexpected normalization: %+v", got)
	}
	if got.WaybarText != "{month} {day}" {
		t.Errorf("WaybarText = %q", got.WaybarText)
	}
}

func TestSet(t *testing.T) {
	c := Defaults()
	var err error
	c, err = Set(c, "language", "en")
	if err != nil {
		t.Fatal(err)
	}
	if c.Language != "en" {
		t.Errorf("Language = %q", c.Language)
	}
	c, err = Set(c, "show_qen", "false")
	if err != nil {
		t.Fatal(err)
	}
	if c.ShowQen {
		t.Error("ShowQen should be false")
	}
	c, err = Set(c, "date_format", "{month} {day}")
	if err != nil {
		t.Fatal(err)
	}
	if c.DateFormat != "{month} {day}" {
		t.Errorf("DateFormat = %q", c.DateFormat)
	}

	if _, err := Set(c, "language", "fr"); err == nil {
		t.Error("expected invalid language error")
	}
	if _, err := Set(c, "numerals", "roman"); err == nil {
		t.Error("expected invalid numerals error")
	}
	if _, err := Set(c, "theme", "blue"); err == nil {
		t.Error("expected invalid theme error")
	}
	if _, err := Set(c, "unknown", "x"); err == nil {
		t.Error("expected unknown key error")
	}
}

func TestDefaultPathWithEnv(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("ZARE_CONFIG_DIR", dir)
	got, err := DefaultPath()
	if err != nil {
		t.Fatal(err)
	}
	if want := filepath.Join(dir, "config.json"); got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}
