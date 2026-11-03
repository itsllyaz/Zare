// Package calendar implements the Ethiopian calendar and its conversion to
// and from the proleptic Gregorian calendar.
//
// The Ethiopian calendar has 12 months of 30 days followed by a 13th month,
// Pagume, with 5 or 6 days. Ethiopian year y is a leap year when y%4 == 3.
package calendar

import "time"

// Language identifiers used by the calendar and formatter.
const (
	LangEnglish = "en"
	LangAmharic = "am"
)

// Date is a date in the Ethiopian calendar.
type Date struct {
	Year  int `json:"year"`
	Month int `json:"month"`
	Day   int `json:"day"`
}

// IsLeapYear reports whether the Ethiopian year has six Pagume days.
func (d Date) IsLeapYear() bool {
	return IsLeapYear(d.Year)
}

// IsLeapYear reports whether an Ethiopian year has six Pagume days.
func IsLeapYear(year int) bool {
	return year%4 == 3
}

// DaysInMonth returns the number of days in the date's Ethiopian month.
func (d Date) DaysInMonth() int {
	return DaysInMonth(d.Year, d.Month)
}

// DaysInMonth returns the number of days in an Ethiopian month.
func DaysInMonth(year, month int) int {
	if month == 13 {
		if IsLeapYear(year) {
			return 6
		}
		return 5
	}
	return 30
}

// Valid reports whether the date is a real Ethiopian calendar date.
func (d Date) Valid() bool {
	if d.Year < 1 || d.Year > 9999 || d.Month < 1 || d.Month > 13 {
		return false
	}
	return d.Day >= 1 && d.Day <= DaysInMonth(d.Year, d.Month)
}

// JDN returns the Julian Day Number of the Ethiopian date.
func (d Date) JDN() int {
	return EthiopianToJDN(d.Year, d.Month, d.Day)
}

// Weekday returns the weekday with Sunday = 0.
func (d Date) Weekday() int {
	return WeekdayFromJDN(d.JDN())
}

// Today returns today's Ethiopian date in loc. A nil location means time.Local.
func Today(loc *time.Location) Date {
	if loc == nil {
		loc = time.Local
	}
	return FromTime(time.Now().In(loc))
}

// FromTime converts the calendar date carried by t (in t's location) to the
// Ethiopian calendar. Time-of-day information is ignored.
func FromTime(t time.Time) Date {
	d, err := FromGregorian(t.Year(), int(t.Month()), t.Day())
	if err != nil {
		return Date{}
	}
	return d
}
