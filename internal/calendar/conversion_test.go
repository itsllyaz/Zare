package calendar

import "testing"

func TestKnownGregorianToEthiopian(t *testing.T) {
	cases := []struct {
		gy, gm, gd int
		ey, em, ed int
	}{
		{2023, 9, 12, 2016, 1, 1},
		{2024, 9, 11, 2017, 1, 1},
		{2025, 9, 11, 2018, 1, 1},
		{2026, 9, 11, 2019, 1, 1},
		{2023, 9, 11, 2015, 13, 6},
		{2024, 9, 10, 2016, 13, 5},
		{2025, 9, 10, 2017, 13, 5},
		{2018, 9, 11, 2011, 1, 1},
		{2007, 9, 12, 2000, 1, 1},
		{2026, 11, 3, 2019, 2, 24},
	}
	for _, tc := range cases {
		got, err := FromGregorian(tc.gy, tc.gm, tc.gd)
		if err != nil {
			t.Fatalf("FromGregorian(%d-%02d-%02d): %v", tc.gy, tc.gm, tc.gd, err)
		}
		want := Date{Year: tc.ey, Month: tc.em, Day: tc.ed}
		if got != want {
			t.Errorf("%04d-%02d-%02d = %+v, want %+v", tc.gy, tc.gm, tc.gd, got, want)
		}
	}
}

func TestKnownEthiopianToGregorian(t *testing.T) {
	cases := []struct {
		d          Date
		gy, gm, gd int
	}{
		{Date{2016, 1, 1}, 2023, 9, 12},
		{Date{2015, 13, 6}, 2023, 9, 11},
		{Date{2019, 2, 24}, 2026, 11, 3},
		{Date{2000, 1, 1}, 2007, 9, 12},
	}
	for _, tc := range cases {
		gy, gm, gd, err := tc.d.ToGregorian()
		if err != nil {
			t.Fatalf("%+v.ToGregorian(): %v", tc.d, err)
		}
		if gy != tc.gy || gm != tc.gm || gd != tc.gd {
			t.Errorf("%+v = %04d-%02d-%02d, want %04d-%02d-%02d", tc.d, gy, gm, gd, tc.gy, tc.gm, tc.gd)
		}
	}
}

func TestGregorianRoundTrip(t *testing.T) {
	for year := 1900; year <= 2100; year++ {
		for month := 1; month <= 12; month++ {
			for day := 1; day <= daysInGregorianMonth(year, month); day++ {
				e, err := FromGregorian(year, month, day)
				if err != nil {
					t.Fatalf("FromGregorian(%d-%02d-%02d): %v", year, month, day, err)
				}
				gy, gm, gd, err := e.ToGregorian()
				if err != nil {
					t.Fatalf("%+v.ToGregorian(): %v", e, err)
				}
				if gy != year || gm != month || gd != day {
					t.Fatalf("round trip %04d-%02d-%02d -> %+v -> %04d-%02d-%02d",
						year, month, day, e, gy, gm, gd)
				}
			}
		}
	}
}

func TestEthiopianRoundTrip(t *testing.T) {
	for year := 1900; year <= 2100; year++ {
		for month := 1; month <= 13; month++ {
			for day := 1; day <= DaysInMonth(year, month); day++ {
				d := Date{Year: year, Month: month, Day: day}
				gy, gm, gd, err := d.ToGregorian()
				if err != nil {
					t.Fatalf("%+v.ToGregorian(): %v", d, err)
				}
				got, err := FromGregorian(gy, gm, gd)
				if err != nil {
					t.Fatalf("FromGregorian(%d-%02d-%02d): %v", gy, gm, gd, err)
				}
				if got != d {
					t.Fatalf("round trip %+v -> %04d-%02d-%02d -> %+v", d, gy, gm, gd, got)
				}
			}
		}
	}
}

func TestLeapYearsAndPagume(t *testing.T) {
	cases := []struct {
		year int
		leap bool
		days int
	}{
		{2011, true, 6},
		{2012, false, 5},
		{2015, true, 6},
		{2016, false, 5},
		{2019, true, 6},
		{2020, false, 5},
		{2023, true, 6},
	}
	for _, tc := range cases {
		if got := IsLeapYear(tc.year); got != tc.leap {
			t.Errorf("IsLeapYear(%d) = %v, want %v", tc.year, got, tc.leap)
		}
		if got := DaysInMonth(tc.year, 13); got != tc.days {
			t.Errorf("DaysInMonth(%d, 13) = %d, want %d", tc.year, got, tc.days)
		}
		if got := DaysInMonth(tc.year, 1); got != 30 {
			t.Errorf("DaysInMonth(%d, 1) = %d, want 30", tc.year, got)
		}
	}
}

func TestWeekdays(t *testing.T) {
	cases := []struct {
		g    timeLike
		want int
	}{
		{timeLike{2026, 11, 1}, 0},
		{timeLike{2026, 11, 2}, 1},
		{timeLike{2026, 11, 3}, 2},
		{timeLike{2026, 10, 31}, 6},
	}
	for _, tc := range cases {
		d, err := FromGregorian(tc.g.y, tc.g.m, tc.g.d)
		if err != nil {
			t.Fatal(err)
		}
		if got := d.Weekday(); got != tc.want {
			t.Errorf("%+v weekday = %d, want %d", d, got, tc.want)
		}
	}
}

type timeLike struct{ y, m, d int }

func TestEpoch(t *testing.T) {
	if got := EthiopianToJDN(1, 1, 1); got != 1724221 {
		t.Errorf("EthiopianToJDN(1,1,1) = %d, want 1724221", got)
	}
	if got := JDNToEthiopian(1724221); got != (Date{1, 1, 1}) {
		t.Errorf("JDNToEthiopian(1724221) = %+v, want 1-1-1", got)
	}
}

func TestInvalidDates(t *testing.T) {
	if _, err := FromGregorian(2023, 2, 29); err == nil {
		t.Error("expected invalid Gregorian date error")
	}
	if (Date{2020, 13, 6}).Valid() {
		t.Error("2020 Pagume 6 should be invalid")
	}
	if !(Date{2015, 13, 6}).Valid() {
		t.Error("2015 Pagume 6 should be valid")
	}
	if _, _, _, err := (Date{2019, 2, 31}).ToGregorian(); err == nil {
		t.Error("expected invalid Ethiopian date error")
	}
}
