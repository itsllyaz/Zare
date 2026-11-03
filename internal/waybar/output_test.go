package waybar

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"github.com/yafetgetachew/zare/internal/calendar"
	"github.com/yafetgetachew/zare/internal/config"
)

var (
	testDate = calendar.Date{Year: 2019, Month: 2, Day: 24}
	testTime = time.Date(2026, 11, 3, 10, 0, 0, 0, time.UTC)
)

func TestBuildAmharicDefaults(t *testing.T) {
	out := Build(testDate, testTime, config.Defaults())
	if out.Text != "ጥቅምት 24" {
		t.Errorf("Text = %q", out.Text)
	}
	if out.Tooltip != "ማክሰኞ, 3 ኖቬምበር 2026 | ጥቅምት 24, 2019" {
		t.Errorf("Tooltip = %q", out.Tooltip)
	}
	if out.Class != Class {
		t.Errorf("Class = %q", out.Class)
	}
	if out.Alt != "Tikimt 24" {
		t.Errorf("Alt = %q", out.Alt)
	}
}

func TestBuildEnglish(t *testing.T) {
	cfg := config.Defaults()
	cfg.Language = "en"
	out := Build(testDate, testTime, cfg)
	if out.Text != "Tikimt 24" {
		t.Errorf("Text = %q", out.Text)
	}
	if out.Tooltip != "Tuesday, November 3, 2026 | Tikimt 24, 2019" {
		t.Errorf("Tooltip = %q", out.Tooltip)
	}
	if out.Alt != "ጥቅምት 24" {
		t.Errorf("Alt = %q", out.Alt)
	}
}

func TestBuildGeez(t *testing.T) {
	cfg := config.Defaults()
	cfg.Numerals = "geez"
	cfg.WaybarText = "{month} {day} {year}"
	out := Build(testDate, testTime, cfg)
	if out.Text != "ጥቅምት ፳፬ ፳፻፲፱" {
		t.Errorf("Text = %q", out.Text)
	}
}

func TestBuildCustomTemplates(t *testing.T) {
	cfg := config.Defaults()
	cfg.WaybarText = "{month} {day} {qen} {year} {am}"
	cfg.WaybarTooltip = "{iso}"
	out := Build(testDate, testTime, cfg)
	if out.Text != "ጥቅምት 24 ቀን 2019 ዓ.ም." {
		t.Errorf("Text = %q", out.Text)
	}
	if out.Tooltip != "2026-11-03" {
		t.Errorf("Tooltip = %q", out.Tooltip)
	}
}

func TestBuildEmptyTemplateFallsBack(t *testing.T) {
	cfg := config.Defaults()
	cfg.WaybarText = ""
	cfg.WaybarTooltip = ""
	out := Build(testDate, testTime, cfg)
	if out.Text == "" || out.Tooltip == "" {
		t.Errorf("expected fallbacks, got %+v", out)
	}
}

func TestJSONIsValid(t *testing.T) {
	data, err := JSON(Build(testDate, testTime, config.Defaults()))
	if err != nil {
		t.Fatal(err)
	}
	if !json.Valid(data) {
		t.Fatalf("invalid JSON: %s", data)
	}
	if strings.Contains(string(data), "\n") {
		t.Error("JSON should be a single object without embedded newlines")
	}
	var decoded map[string]any
	if err := json.Unmarshal(data, &decoded); err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"text", "tooltip", "class"} {
		if _, ok := decoded[key]; !ok {
			t.Errorf("missing key %q", key)
		}
	}
}
