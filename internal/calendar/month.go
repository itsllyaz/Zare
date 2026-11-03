package calendar

import "fmt"

// MonthDay is one day in a rendered Ethiopian month.
type MonthDay struct {
	Day      int       `json:"day"`
	DayGeez  string    `json:"day_geez"`
	Weekday  int       `json:"weekday"`
	IsToday  bool      `json:"is_today"`
	Holidays []Holiday `json:"holidays,omitempty"`
}

// Month is a complete Ethiopian month view.
type Month struct {
	Year         int        `json:"year"`
	YearGeez     string     `json:"year_geez"`
	Month        int        `json:"month"`
	MonthNameEN  string     `json:"month_name_en"`
	MonthNameAM  string     `json:"month_name_am"`
	DaysInMonth  int        `json:"days_in_month"`
	FirstWeekday int        `json:"first_weekday"`
	Days         []MonthDay `json:"days"`
}

// BuildMonth builds a month view. today is used to mark the current day.
// Holidays are included in the result; callers can hide them in the UI.
func BuildMonth(year, month int, today Date) (Month, error) {
	if year < 1 || year > 9999 {
		return Month{}, fmt.Errorf("invalid Ethiopian year %d", year)
	}
	if month < 1 || month > 13 {
		return Month{}, fmt.Errorf("invalid Ethiopian month %d", month)
	}

	first := Date{Year: year, Month: month, Day: 1}
	if !first.Valid() {
		return Month{}, fmt.Errorf("invalid Ethiopian month %04d-%02d", year, month)
	}

	daysInMonth := DaysInMonth(year, month)
	holidays := MonthHolidays(year, month)
	days := make([]MonthDay, 0, daysInMonth)
	for day := 1; day <= daysInMonth; day++ {
		d := Date{Year: year, Month: month, Day: day}
		days = append(days, MonthDay{
			Day:      day,
			DayGeez:  GeezNumeral(day),
			Weekday:  d.Weekday(),
			IsToday:  d == today,
			Holidays: holidays[day],
		})
	}

	return Month{
		Year:         year,
		YearGeez:     GeezNumeral(year),
		Month:        month,
		MonthNameEN:  MonthName(month, LangEnglish),
		MonthNameAM:  MonthName(month, LangAmharic),
		DaysInMonth:  daysInMonth,
		FirstWeekday: first.Weekday(),
		Days:         days,
	}, nil
}
