// Package application wires configuration, time, calendar and formatter
// together for the CLI and the GUI bridge.
package application

import (
	"time"

	"github.com/yafetgetachew/zare/internal/calendar"
	"github.com/yafetgetachew/zare/internal/config"
	"github.com/yafetgetachew/zare/internal/formatter"
	"github.com/yafetgetachew/zare/internal/waybar"
)

// App is a configured calendar application instance.
type App struct {
	Config      config.Config
	Location    *time.Location
	LocationErr error
	Now         func() time.Time
}

// New resolves the configured timezone and returns an App. An invalid
// timezone falls back to the local timezone and is reported in LocationErr.
func New(cfg config.Config) *App {
	cfg = cfg.Normalized()
	loc := time.Local
	var locErr error
	if cfg.Timezone != "" {
		loc, locErr = time.LoadLocation(cfg.Timezone)
		if locErr != nil {
			loc = time.Local
		}
	}
	return &App{Config: cfg, Location: loc, LocationErr: locErr, Now: time.Now}
}

// NowLocal returns the current time in the configured timezone.
func (a *App) NowLocal() time.Time {
	now := a.Now
	if now == nil {
		now = time.Now
	}
	if a.Location == nil {
		return now().In(time.Local)
	}
	return now().In(a.Location)
}

// Today returns today's Ethiopian date and the Gregorian time it came from.
func (a *App) Today() (calendar.Date, time.Time) {
	g := a.NowLocal()
	return calendar.FromTime(g), g
}

// Options returns formatter options derived from the configuration.
func (a *App) Options() formatter.Options {
	return formatter.Options{
		Language:        a.Config.Language,
		Numerals:        a.Config.Numerals,
		DateFormat:      a.Config.DateFormat,
		ShowQen:         a.Config.ShowQen,
		ShowAmeteMihret: a.Config.ShowAmeteMihret,
	}
}

// Month builds the Ethiopian month view, marking today.
func (a *App) Month(year, month int) (calendar.Month, error) {
	today, _ := a.Today()
	return calendar.BuildMonth(year, month, today)
}

// Waybar returns the Waybar output for today.
func (a *App) Waybar() waybar.Output {
	d, g := a.Today()
	return waybar.Build(d, g, a.Config)
}
