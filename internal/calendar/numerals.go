package calendar

import "strconv"

// Numeral system identifiers.
const (
	NumeralsArabic = "arabic"
	NumeralsGeez   = "geez"
)

var geezDigits = [...]string{"", "፩", "፪", "፫", "፬", "፭", "፮", "፯", "፰", "፱"}
var geezTens = [...]string{"", "፲", "፳", "፴", "፵", "፶", "፷", "፸", "፹", "፺"}

// GeezNumeral converts a non-negative integer to Ge'ez numerals.
//
// ፻ represents one hundred, ፲፻ one thousand and ፼ ten thousand. Larger
// values compose the same way (for example ፳፻፲፱ = 2019 and ፻፼ = 1,000,000),
// so the conversion is mathematically correct beyond the range needed by
// calendar years.
func GeezNumeral(n int) string {
	if n <= 0 {
		if n == 0 {
			return "0"
		}
		return strconv.Itoa(n)
	}
	return geez(n)
}

func geez(n int) string {
	switch {
	case n < 10:
		return geezDigits[n]
	case n < 100:
		tens, ones := n/10, n%10
		if ones == 0 {
			return geezTens[tens]
		}
		return geezTens[tens] + geezDigits[ones]
	case n < 10000:
		hundreds, rest := n/100, n%100
		var out string
		if hundreds == 1 {
			out = "፻"
		} else {
			out = geez(hundreds) + "፻"
		}
		if rest != 0 {
			out += geez(rest)
		}
		return out
	default:
		high, rest := n/10000, n%10000
		var out string
		if high == 1 {
			out = "፼"
		} else {
			out = geez(high) + "፼"
		}
		if rest != 0 {
			out += geez(rest)
		}
		return out
	}
}

// Number formats n in the requested numeral system.
func Number(n int, numerals string) string {
	if numerals == NumeralsGeez {
		return GeezNumeral(n)
	}
	return strconv.Itoa(n)
}
