// Package waybar produces output for Waybar's custom module JSON protocol.
package waybar

import (
	"encoding/json"
	"strings"
	"time"

	"github.com/yafetgetachew/zare/internal/calendar"
	"github.com/yafetgetachew/zare/internal/config"
	"github.com/yafetgetachew/zare/internal/formatter"
)

// Class is the CSS class attached to the Waybar module.
const Class = "ethiopian-calendar"

// Output is the JSON object consumed by Waybar.
type Output struct {
	Text    string `json:"text"`
	Tooltip string `json:"tooltip"`
	Class   string `json:"class"`
	Alt     string `json:"alt,omitempty"`
}

// Build creates the Waybar output for an Ethiopian date and its Gregorian
// counterpart.
func Build(d calendar.Date, g time.Time, cfg config.Config) Output {
	o := formatter.Options{
		Language:        cfg.Language,
		Numerals:        cfg.Numerals,
		DateFormat:      cfg.DateFormat,
		ShowQen:         cfg.ShowQen,
		ShowAmeteMihret: cfg.ShowAmeteMihret,
	}
	text := strings.TrimSpace(formatter.FormatTemplate(d, g, o, cfg.WaybarText))
	if text == "" {
		text = formatter.FormatDate(d, g, o)
	}
	tooltip := strings.TrimSpace(formatter.FormatTemplate(d, g, o, cfg.WaybarTooltip))
	if tooltip == "" {
		tooltip = formatter.FormatGregorian(g, o) + " | " + formatter.FormatDate(d, g, o)
	}

	altOptions := o
	if o.Language == calendar.LangAmharic {
		altOptions.Language = calendar.LangEnglish
	} else {
		altOptions.Language = calendar.LangAmharic
	}
	alt := strings.TrimSpace(formatter.FormatTemplate(d, g, altOptions, cfg.WaybarText))

	return Output{
		Text:    text,
		Tooltip: tooltip,
		Class:   Class,
		Alt:     alt,
	}
}

// JSON marshals the output.
func JSON(o Output) ([]byte, error) {
	return json.Marshal(o)
}
