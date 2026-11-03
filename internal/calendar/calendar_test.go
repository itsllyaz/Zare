package calendar

import (
	"testing"
	"time"
)

func TestBuildMonth(t *testing.T) {
	today := Date{Year: 2019, Month: 2, Day: 24}
	month, err := BuildMonth(2019, 2, today)
	if err != nil {
		t.Fatal(err)
	}
	if month.Year != 2019 || month.Month != 2 {
		t.Errorf("unexpected month header: %+v", month)
	}
	if month.MonthNameEN != "Tikimt" || month.MonthNameAM != "ጥቅምት" {
		t.Errorf("unexpected month names: %q / %q", month.MonthNameEN, month.MonthNameAM)
	}
	if month.YearGeez != "፳፻፲፱" {
		t.Errorf("YearGeez = %q", month.YearGeez)
	}
	if month.DaysInMonth != 30 || len(month.Days) != 30 {
		t.Errorf("days = %d/%d, want 30", month.DaysInMonth, len(month.Days))
	}
	if month.FirstWeekday != 0 {
		t.Errorf("FirstWeekday = %d, want 0 (Sunday)", month.FirstWeekday)
	}
	if month.Days[23].Day != 24 || !month.Days[23].IsToday {
		t.Errorf("day 24 not marked today: %+v", month.Days[23])
	}
	if month.Days[0].Weekday != month.FirstWeekday {
		t.Errorf("first day weekday mismatch")
	}
}

func TestBuildPagume(t *testing.T) {
	month, err := BuildMonth(2015, 13, Date{2019, 2, 24})
	if err != nil {
		t.Fatal(err)
	}
	if month.DaysInMonth != 6 || len(month.Days) != 6 {
		t.Errorf("2015 Pagume has %d days, want 6", month.DaysInMonth)
	}
	month, err = BuildMonth(2016, 13, Date{2019, 2, 24})
	if err != nil {
		t.Fatal(err)
	}
	if month.DaysInMonth != 5 || len(month.Days) != 5 {
		t.Errorf("2016 Pagume has %d days, want 5", month.DaysInMonth)
	}
	if month.MonthNameEN != "Pagume" || month.MonthNameAM != "ጳጉሜ" {
		t.Errorf("unexpected Pagume names: %q / %q", month.MonthNameEN, month.MonthNameAM)
	}
}

func TestBuildMonthInvalid(t *testing.T) {
	if _, err := BuildMonth(2019, 14, Date{}); err == nil {
		t.Error("expected error for month 14")
	}
	if _, err := BuildMonth(0, 1, Date{}); err == nil {
		t.Error("expected error for year 0")
	}
}

func TestFixedAndMovableHolidays(t *testing.T) {
	if got := FixedHolidays(1, 1); len(got) == 0 || got[0].NameEN != "Enkutatash (New Year)" {
		t.Errorf("Enkutatash missing: %+v", got)
	}
	if got := FixedHolidays(4, 29); len(got) == 0 || got[0].NameEN != "Genna (Christmas)" {
		t.Errorf("Genna missing: %+v", got)
	}
	if got := FixedHolidays(2, 12); len(got) != 0 {
		t.Errorf("unexpected holiday on 2/12: %+v", got)
	}

	// Orthodox Easter 2026 is 12 April 2026, which is Miazia 4, 2018.
	got := Holidays(2018, 8, 4)
	found := false
	for _, h := range got {
		if h.NameEN == "Fasika (Easter)" {
			found = true
		}
	}
	if !found {
		t.Errorf("Fasika missing from 2018-08-04: %+v", got)
	}
}

func TestOrthodoxEasterKnownYears(t *testing.T) {
	cases := []struct {
		gregorianYear int
		month, day    int
	}{
		{2024, 5, 5},
		{2025, 4, 20},
		{2026, 4, 12},
		{2027, 5, 2},
	}
	for _, tc := range cases {
		jdn := OrthodoxEasterJDN(tc.gregorianYear)
		y, m, d := JDNToGregorian(jdn)
		if y != tc.gregorianYear || m != tc.month || d != tc.day {
			t.Errorf("Orthodox Easter %d = %04d-%02d-%02d, want %04d-%02d-%02d",
				tc.gregorianYear, y, m, d, tc.gregorianYear, tc.month, tc.day)
		}
	}
}

func TestNames(t *testing.T) {
	if got := MonthName(1, LangEnglish); got != "Meskerem" {
		t.Errorf("English month 1 = %q", got)
	}
	if got := MonthName(13, LangAmharic); got != "ጳጉሜ" {
		t.Errorf("Amharic month 13 = %q", got)
	}
	if got := WeekdayName(2, LangEnglish); got != "Tuesday" {
		t.Errorf("English weekday 2 = %q", got)
	}
	if got := WeekdayName(2, LangAmharic); got != "ማክሰኞ" {
		t.Errorf("Amharic weekday 2 = %q", got)
	}
}

func TestFromTimeUsesCalendarDate(t *testing.T) {
	loc := time.FixedZone("test", 3*3600)
	g := time.Date(2026, 11, 3, 23, 59, 0, 0, loc)
	if got, want := FromTime(g), (Date{2019, 2, 24}); got != want {
		t.Errorf("FromTime(%v) = %+v, want %+v", g, got, want)
	}
}
