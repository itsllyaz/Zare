// Package formatter renders Ethiopian dates in English or Amharic, with
// Arabic or Ge'ez numerals, using either a built-in format or a small token
// template.
package formatter

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/yafetgetachew/zare/internal/calendar"
)

// Options controls date formatting.
type Options struct {
	Language        string
	Numerals        string
	DateFormat      string // "text", "numeric", or a template containing {tokens}
	ShowQen         bool
	ShowAmeteMihret bool
}

// Normalize validates and fills formatting options with defaults.
func (o Options) Normalize() Options {
	o.Language = calendar.NormalizeLanguage(o.Language)
	o.Numerals = calendar.NormalizeNumerals(o.Numerals)
	if strings.TrimSpace(o.DateFormat) == "" {
		o.DateFormat = "text"
	}
	return o
}

// FormatDate formats an Ethiopian date. g is the corresponding Gregorian
// date; it is only needed for template tokens and is derived when zero.
func FormatDate(d calendar.Date, g time.Time, o Options) string {
	o = o.Normalize()
	switch o.DateFormat {
	case "text":
		return formatText(d, o)
	case "numeric":
		return formatNumeric(d, o)
	default:
		return FormatTemplate(d, g, o, o.DateFormat)
	}
}

// FormatGregorian formats a Gregorian date for tooltips and date cards.
func FormatGregorian(t time.Time, o Options) string {
	o = o.Normalize()
	weekday := calendar.WeekdayName(int(t.Weekday()), o.Language)
	return weekday + ", " + formatGregorianDateOnly(t, o)
}

// formatGregorianDateOnly formats the Gregorian date without its weekday.
func formatGregorianDateOnly(t time.Time, o Options) string {
	o = o.Normalize()
	month := calendar.GregorianMonthName(int(t.Month()), o.Language)
	if o.Language == calendar.LangAmharic {
		return fmt.Sprintf("%d %s %d", t.Day(), month, t.Year())
	}
	return fmt.Sprintf("%s %d, %d", month, t.Day(), t.Year())
}

// FormatWeekday returns the localized Ethiopian weekday for d.
func FormatWeekday(d calendar.Date, o Options) string {
	o = o.Normalize()
	return calendar.WeekdayName(d.Weekday(), o.Language)
}

// FormatTemplate replaces tokens in tmpl. Unknown tokens are left untouched.
//
// Supported tokens:
//
//	{year} {month} {day} {weekday} {qen} {am} {date}
//	{gregorian_weekday} {gregorian_date} {gyear} {gmonth} {gday} {iso}
func FormatTemplate(d calendar.Date, g time.Time, o Options, tmpl string) string {
	o = o.Normalize()
	if g.IsZero() {
		if y, m, day, err := d.ToGregorian(); err == nil {
			g = time.Date(y, time.Month(m), day, 0, 0, 0, 0, time.UTC)
		}
	}

	qen, am := "", ""
	if o.Language == calendar.LangAmharic {
		if o.ShowQen {
			qen = "ቀን"
		}
		if o.ShowAmeteMihret {
			am = "ዓ.ም."
		}
	}

	repl := map[string]string{
		"{year}":              calendar.Number(d.Year, o.Numerals),
		"{month}":             calendar.MonthName(d.Month, o.Language),
		"{day}":               calendar.Number(d.Day, o.Numerals),
		"{weekday}":           calendar.WeekdayName(d.Weekday(), o.Language),
		"{qen}":               qen,
		"{am}":                am,
		"{date}":              formatText(d, o),
		"{gregorian_weekday}": calendar.WeekdayName(int(g.Weekday()), o.Language),
		"{gregorian_date}":    formatGregorianDateOnly(g, o),
		"{gyear}":             strconv.Itoa(g.Year()),
		"{gmonth}":            calendar.GregorianMonthName(int(g.Month()), o.Language),
		"{gday}":              strconv.Itoa(g.Day()),
		"{iso}":               g.Format("2006-01-02"),
	}
	tokens := make([]string, 0, len(repl))
	for token := range repl {
		tokens = append(tokens, token)
	}
	sort.Slice(tokens, func(i, j int) bool { return len(tokens[i]) > len(tokens[j]) })

	out := tmpl
	for _, token := range tokens {
		out = strings.ReplaceAll(out, token, repl[token])
	}
	return strings.Join(strings.Fields(out), " ")
}

func formatText(d calendar.Date, o Options) string {
	day := calendar.Number(d.Day, o.Numerals)
	year := calendar.Number(d.Year, o.Numerals)
	month := calendar.MonthName(d.Month, o.Language)

	if o.Language == calendar.LangAmharic {
		out := month + " " + day
		if o.ShowQen {
			out += " ቀን"
		}
		out += " " + year
		if o.ShowAmeteMihret {
			out += " ዓ.ም."
		}
		return out
	}
	return fmt.Sprintf("%s %s, %s", month, day, year)
}

func formatNumeric(d calendar.Date, o Options) string {
	if o.Numerals == calendar.NumeralsGeez {
		return fmt.Sprintf("%s/%s/%s",
			calendar.GeezNumeral(d.Day),
			calendar.GeezNumeral(d.Month),
			calendar.GeezNumeral(d.Year),
		)
	}
	return fmt.Sprintf("%02d/%02d/%04d", d.Day, d.Month, d.Year)
}
