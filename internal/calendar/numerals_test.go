package calendar

import "testing"

func TestGeezNumerals(t *testing.T) {
	cases := map[int]string{
		0:        "0",
		1:        "፩",
		9:        "፱",
		10:       "፲",
		11:       "፲፩",
		19:       "፲፱",
		20:       "፳",
		23:       "፳፫",
		99:       "፺፱",
		100:      "፻",
		101:      "፻፩",
		110:      "፻፲",
		123:      "፻፳፫",
		999:      "፱፻፺፱",
		1000:     "፲፻",
		1001:     "፲፻፩",
		1234:     "፲፪፻፴፬",
		2019:     "፳፻፲፱",
		2026:     "፳፻፳፮",
		9999:     "፺፱፻፺፱",
		10000:    "፼",
		10001:    "፼፩",
		12345:    "፼፳፫፻፵፭",
		100000:   "፲፼",
		1000000:  "፻፼",
		10000000: "፲፻፼",
	}
	for n, want := range cases {
		if got := GeezNumeral(n); got != want {
			t.Errorf("GeezNumeral(%d) = %q, want %q", n, got, want)
		}
	}
}

func TestNumber(t *testing.T) {
	if got := Number(23, NumeralsArabic); got != "23" {
		t.Errorf("Number(23, arabic) = %q", got)
	}
	if got := Number(23, NumeralsGeez); got != "፳፫" {
		t.Errorf("Number(23, geez) = %q", got)
	}
	if got := Number(23, "bogus"); got != "23" {
		t.Errorf("Number(23, bogus) = %q", got)
	}
}
