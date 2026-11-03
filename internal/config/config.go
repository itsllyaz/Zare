// Package config loads and saves Zare's small JSON configuration file.
package config

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/yafetgetachew/zare/internal/calendar"
)

// Config contains all persisted user preferences.
type Config struct {
	Language        string `json:"language"`
	Numerals        string `json:"numerals"`
	DateFormat      string `json:"date_format"`
	ShowQen         bool   `json:"show_qen"`
	ShowAmeteMihret bool   `json:"show_amete_mihret"`
	Theme           string `json:"theme"`
	ShowHolidays    bool   `json:"show_holidays"`
	WaybarText      string `json:"waybar_text"`
	WaybarTooltip   string `json:"waybar_tooltip"`
	Timezone        string `json:"timezone,omitempty"`
}

// Defaults returns Zare's default configuration.
func Defaults() Config {
	return Config{
		Language:        calendar.LangAmharic,
		Numerals:        calendar.NumeralsArabic,
		DateFormat:      "text",
		ShowQen:         true,
		ShowAmeteMihret: true,
		Theme:           "system",
		ShowHolidays:    true,
		WaybarText:      "{month} {day}",
		WaybarTooltip:   "{gregorian_weekday}, {gregorian_date} | {month} {day}, {year}",
	}
}

// Normalized returns a copy with invalid or empty values replaced by defaults.
func (c Config) Normalized() Config {
	d := Defaults()
	c.Language = calendar.NormalizeLanguage(c.Language)
	c.Numerals = calendar.NormalizeNumerals(c.Numerals)
	c.DateFormat = strings.TrimSpace(c.DateFormat)
	if c.DateFormat == "" {
		c.DateFormat = d.DateFormat
	} else if c.DateFormat != "text" && c.DateFormat != "numeric" && !strings.Contains(c.DateFormat, "{") {
		c.DateFormat = d.DateFormat
	}
	switch c.Theme {
	case "system", "light", "dark":
	default:
		c.Theme = d.Theme
	}
	if strings.TrimSpace(c.WaybarText) == "" {
		c.WaybarText = d.WaybarText
	}
	if strings.TrimSpace(c.WaybarTooltip) == "" {
		c.WaybarTooltip = d.WaybarTooltip
	}
	c.Timezone = strings.TrimSpace(c.Timezone)
	return c
}

// DefaultPath returns $XDG_CONFIG_HOME/zare/config.json, or the platform
// user-config equivalent.
func DefaultPath() (string, error) {
	if dir := os.Getenv("ZARE_CONFIG_DIR"); dir != "" {
		return filepath.Join(dir, "config.json"), nil
	}
	dir, err := os.UserConfigDir()
	if err != nil || dir == "" {
		home, homeErr := os.UserHomeDir()
		if homeErr != nil {
			return "", fmt.Errorf("cannot determine config directory: %w", err)
		}
		dir = filepath.Join(home, ".config")
	}
	return filepath.Join(dir, "zare", "config.json"), nil
}

// Load reads the default configuration file. A missing file returns defaults.
func Load() (Config, error) {
	path, err := DefaultPath()
	if err != nil {
		return Defaults(), err
	}
	return LoadFile(path)
}

// LoadFile reads a configuration file. Missing files return defaults; a
// malformed file returns defaults plus a descriptive error. Callers can use
// the returned configuration either way.
func LoadFile(path string) (Config, error) {
	defaults := Defaults()
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return defaults, nil
		}
		return defaults, fmt.Errorf("read config %s: %w", path, err)
	}

	cfg := defaults
	dec := json.NewDecoder(bytes.NewReader(data))
	if err := dec.Decode(&cfg); err != nil {
		return defaults, fmt.Errorf("parse config %s: %w", path, err)
	}
	return cfg.Normalized(), nil
}

// Save writes the default configuration file atomically.
func Save(c Config) error {
	path, err := DefaultPath()
	if err != nil {
		return err
	}
	return SaveFile(path, c)
}

// SaveFile writes c to path atomically, creating parent directories as needed.
func SaveFile(path string, c Config) error {
	c = c.Normalized()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("create config directory: %w", err)
	}
	data, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return fmt.Errorf("encode config: %w", err)
	}
	data = append(data, '\n')

	temp, err := os.CreateTemp(filepath.Dir(path), ".config-*.json")
	if err != nil {
		return fmt.Errorf("create temporary config: %w", err)
	}
	tempName := temp.Name()
	defer os.Remove(tempName)
	if err := temp.Chmod(0o644); err != nil {
		temp.Close()
		return fmt.Errorf("chmod temporary config: %w", err)
	}
	if _, err := temp.Write(data); err != nil {
		temp.Close()
		return fmt.Errorf("write temporary config: %w", err)
	}
	if err := temp.Close(); err != nil {
		return fmt.Errorf("close temporary config: %w", err)
	}
	if err := os.Rename(tempName, path); err != nil {
		return fmt.Errorf("replace config: %w", err)
	}
	return nil
}

// Set updates one preference from its string representation.
func Set(c Config, key, value string) (Config, error) {
	value = strings.TrimSpace(value)
	switch key {
	case "language":
		if value != calendar.LangEnglish && value != calendar.LangAmharic {
			return c, fmt.Errorf("language must be %q or %q", calendar.LangEnglish, calendar.LangAmharic)
		}
		c.Language = value
	case "numerals":
		if value != calendar.NumeralsArabic && value != calendar.NumeralsGeez {
			return c, fmt.Errorf("numerals must be %q or %q", calendar.NumeralsArabic, calendar.NumeralsGeez)
		}
		c.Numerals = value
	case "date_format":
		if value == "" {
			return c, fmt.Errorf("date_format cannot be empty")
		}
		c.DateFormat = value
	case "show_qen":
		b, err := strconv.ParseBool(value)
		if err != nil {
			return c, fmt.Errorf("show_qen: %w", err)
		}
		c.ShowQen = b
	case "show_amete_mihret":
		b, err := strconv.ParseBool(value)
		if err != nil {
			return c, fmt.Errorf("show_amete_mihret: %w", err)
		}
		c.ShowAmeteMihret = b
	case "theme":
		if value != "system" && value != "light" && value != "dark" {
			return c, fmt.Errorf("theme must be system, light or dark")
		}
		c.Theme = value
	case "show_holidays":
		b, err := strconv.ParseBool(value)
		if err != nil {
			return c, fmt.Errorf("show_holidays: %w", err)
		}
		c.ShowHolidays = b
	case "waybar_text":
		if value == "" {
			return c, fmt.Errorf("waybar_text cannot be empty")
		}
		c.WaybarText = value
	case "waybar_tooltip":
		if value == "" {
			return c, fmt.Errorf("waybar_tooltip cannot be empty")
		}
		c.WaybarTooltip = value
	case "timezone":
		if value != "" {
			if _, err := time.LoadLocation(value); err != nil {
				return c, fmt.Errorf("timezone: %w", err)
			}
		}
		c.Timezone = value
	default:
		return c, fmt.Errorf("unknown key %q", key)
	}
	return c.Normalized(), nil
}

// Keys returns the supported configuration keys, in display order.
func Keys() []string {
	return []string{
		"language", "numerals", "date_format", "show_qen", "show_amete_mihret",
		"theme", "show_holidays", "waybar_text", "waybar_tooltip", "timezone",
	}
}
