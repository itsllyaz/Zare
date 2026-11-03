package formatter

import (
	"testing"
	"time"

	"github.com/yafetgetachew/zare/internal/calendar"
)

var (
	testDate = calendar.Date{Year: 2019, Month: 2, Day: 24}
	testTime = time.Date(2026, 11, 3, 10, 0, 0, 0, time.UTC)
)

func TestEnglishText(t *testing.T) {
	got := FormatDate(testDate, testTime, Options{Language: calendar.LangEnglish})
	if want := "Tikimt 24, 2019"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestAmharicText(t *testing.T) {
	got := FormatDate(testDate, testTime, Options{
		Language:        calendar.LangAmharic,
		ShowQen:         true,
		ShowAmeteMihret: true,
	})
	if want := "ጥቅምት 24 ቀን 2019 ዓ.ም."; got != want {
		t.Errorf("got %q, want %q", got, want)
	}

	got = FormatDate(testDate, testTime, Options{
		Language:        calendar.LangAmharic,
		ShowQen:         false,
		ShowAmeteMihret: false,
	})
	if want := "ጥቅምት 24 2019"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestGeezText(t *testing.T) {
	got := FormatDate(testDate, testTime, Options{
		Language:        calendar.LangAmharic,
		Numerals:        calendar.NumeralsGeez,
		ShowQen:         true,
		ShowAmeteMihret: true,
	})
	if want := "ጥቅምት ፳፬ ቀን ፳፻፲፱ ዓ.ም."; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestNumeric(t *testing.T) {
	got := FormatDate(testDate, testTime, Options{
		Language:   calendar.LangAmharic,
		DateFormat: "numeric",
	})
	if want := "24/02/2019"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}

	got = FormatDate(testDate, testTime, Options{
		Language:   calendar.LangAmharic,
		Numerals:   calendar.NumeralsGeez,
		DateFormat: "numeric",
	})
	if want := "፳፬/፪/፳፻፲፱"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestGregorian(t *testing.T) {
	got := FormatGregorian(testTime, Options{Language: calendar.LangEnglish})
	if want := "Tuesday, November 3, 2026"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
	got = FormatGregorian(testTime, Options{Language: calendar.LangAmharic})
	if want := "ማክሰኞ, 3 ኖቬምበር 2026"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestTemplates(t *testing.T) {
	cases := []struct {
		name string
		opts Options
		tmpl string
		want string
	}{
		{
			name: "waybar short amharic",
			opts: Options{Language: calendar.LangAmharic},
			tmpl: "{month} {day}",
			want: "ጥቅምት 24",
		},
		{
			name: "waybar short english",
			opts: Options{Language: calendar.LangEnglish},
			tmpl: "{month} {day}",
			want: "Tikimt 24",
		},
		{
			name: "tooltip",
			opts: Options{Language: calendar.LangEnglish},
			tmpl: "{gregorian_weekday}, {gregorian_date} | {month} {day}, {year}",
			want: "Tuesday, November 3, 2026 | Tikimt 24, 2019",
		},
		{
			name: "qen and am",
			opts: Options{Language: calendar.LangAmharic, ShowQen: true, ShowAmeteMihret: true},
			tmpl: "{month} {day} {qen} {year} {am}",
			want: "ጥቅምት 24 ቀን 2019 ዓ.ም.",
		},
		{
			name: "qen and am off",
			opts: Options{Language: calendar.LangAmharic, ShowQen: false, ShowAmeteMihret: false},
			tmpl: "{month} {day} {qen} {year} {am}",
			want: "ጥቅምት 24 2019",
		},
		{
			name: "date token",
			opts: Options{Language: calendar.LangEnglish},
			tmpl: "{date}",
			want: "Tikimt 24, 2019",
		},
		{
			name: "iso token",
			opts: Options{Language: calendar.LangEnglish},
			tmpl: "{iso}",
			want: "2026-11-03",
		},
		{
			name: "geez year",
			opts: Options{Language: calendar.LangAmharic, Numerals: calendar.NumeralsGeez},
			tmpl: "{month} {day} {year}",
			want: "ጥቅምት ፳፬ ፳፻፲፱",
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := FormatTemplate(testDate, testTime, tc.opts, tc.tmpl); got != tc.want {
				t.Errorf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestTemplateDerivesGregorianDate(t *testing.T) {
	got := FormatTemplate(testDate, time.Time{}, Options{}, "{iso}")
	if want := "2026-11-03"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestNormalization(t *testing.T) {
	got := FormatDate(testDate, testTime, Options{Language: "xx", Numerals: "xx"})
	if want := "ጥቅምት 24 2019"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestWeekday(t *testing.T) {
	if got := FormatWeekday(testDate, Options{Language: calendar.LangEnglish}); got != "Tuesday" {
		t.Errorf("got %q", got)
	}
	if got := FormatWeekday(testDate, Options{Language: calendar.LangAmharic}); got != "ማክሰኞ" {
		t.Errorf("got %q", got)
	}
}
