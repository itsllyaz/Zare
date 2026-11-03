package api

import (
	"encoding/json"
	"testing"
	"time"

	"github.com/yafetgetachew/zare/internal/calendar"
	"github.com/yafetgetachew/zare/internal/config"
)

func testService(t *testing.T) *Service {
	t.Helper()
	cfg := config.Defaults()
	cfg.Language = calendar.LangEnglish
	cfg.Numerals = calendar.NumeralsArabic
	cfg.ShowQen = false
	cfg.ShowAmeteMihret = false
	cfg.Timezone = "UTC"

	s := New(cfg)
	fixed := time.Date(2026, 11, 3, 10, 0, 0, 0, time.UTC)
	s.Now = func() time.Time { return fixed }
	return s
}

func TestBootstrap(t *testing.T) {
	s := testService(t)
	b := s.Bootstrap()
	if b.Today.Ethiopian != (calendar.Date{Year: 2019, Month: 2, Day: 24}) {
		t.Errorf("Ethiopian = %+v", b.Today.Ethiopian)
	}
	if b.Today.Gregorian.Year != 2026 || b.Today.Gregorian.Month != 11 || b.Today.Gregorian.Day != 3 {
		t.Errorf("Gregorian = %+v", b.Today.Gregorian)
	}
	if b.Today.Formatted != "Tikimt 24, 2019" {
		t.Errorf("Formatted = %q", b.Today.Formatted)
	}
	if b.Today.GregorianFormatted != "Tuesday, November 3, 2026" {
		t.Errorf("GregorianFormatted = %q", b.Today.GregorianFormatted)
	}
	if b.Today.ISO != "2026-11-03" {
		t.Errorf("ISO = %q", b.Today.ISO)
	}
	if b.Month.Year != 2019 || b.Month.Month != 2 || b.Month.DaysInMonth != 30 {
		t.Errorf("Month = %+v", b.Month)
	}
	if !b.Month.Days[23].IsToday {
		t.Error("day 24 should be today")
	}
}

func TestMonthHandle(t *testing.T) {
	s := testService(t)
	got, err := s.Handle("month", json.RawMessage(`{"year":2015,"month":13}`))
	if err != nil {
		t.Fatal(err)
	}
	m := got.(calendar.Month)
	if m.DaysInMonth != 6 {
		t.Errorf("2015 Pagume days = %d, want 6", m.DaysInMonth)
	}
}

func TestMonthHandleDefaultsToToday(t *testing.T) {
	s := testService(t)
	got, err := s.Handle("month", json.RawMessage(`{}`))
	if err != nil {
		t.Fatal(err)
	}
	m := got.(calendar.Month)
	if m.Year != 2019 || m.Month != 2 {
		t.Errorf("month = %d/%d, want 2019/2", m.Year, m.Month)
	}
}

func TestSaveSettings(t *testing.T) {
	s := testService(t)
	var saved config.Config
	s.Save = func(c config.Config) error {
		saved = c
		return nil
	}

	next := config.Defaults()
	next.Language = calendar.LangAmharic
	next.Numerals = calendar.NumeralsGeez
	next.ShowQen = true
	next.ShowAmeteMihret = true
	next.Timezone = "UTC"
	data, _ := json.Marshal(next)

	got, err := s.Handle("save_settings", data)
	if err != nil {
		t.Fatal(err)
	}
	result := got.(SaveSettingsResult)
	if result.Settings.Language != "am" || result.Settings.Numerals != "geez" {
		t.Errorf("settings = %+v", result.Settings)
	}
	if result.Today.Formatted != "ጥቅምት ፳፬ ቀን ፳፻፲፱ ዓ.ም." {
		t.Errorf("Formatted = %q", result.Today.Formatted)
	}
	if saved.Language != "am" {
		t.Errorf("Save received %+v", saved)
	}
}

func TestCopy(t *testing.T) {
	s := testService(t)
	var copied string
	s.Copy = func(text string) error {
		copied = text
		return nil
	}
	if _, err := s.Handle("copy", json.RawMessage(`{"text":"hello"}`)); err != nil {
		t.Fatal(err)
	}
	if copied != "hello" {
		t.Errorf("copied %q", copied)
	}
	if _, err := s.Handle("copy", json.RawMessage(`{}`)); err != nil {
		t.Fatal(err)
	}
	if copied != "Tikimt 24, 2019" {
		t.Errorf("copied %q, want formatted date", copied)
	}
}

func TestUnknownMethod(t *testing.T) {
	s := testService(t)
	if _, err := s.Handle("nope", nil); err == nil {
		t.Error("expected unknown method error")
	}
}

func TestSettingsAndDate(t *testing.T) {
	s := testService(t)
	if got := s.Settings().Language; got != "en" {
		t.Errorf("Language = %q", got)
	}
	if got := s.Date().Ethiopian.Day; got != 24 {
		t.Errorf("Day = %d", got)
	}
}
