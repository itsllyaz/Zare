package calendar

import "fmt"

const (
	// JDN of Ethiopian 1 Meskerem 1 (Amete Mihret epoch).
	ethiopianEpochJDN = 1724221
	// Offset used by the inverse cycle formula.
	ethiopianCycleOffset = 1723856
)

// EthiopianToJDN converts an Ethiopian date to a Julian Day Number.
//
// JDN = 1724220 + 365*(y-1) + floor(y/4) + 30*(m-1) + d
//
// The floor(y/4) term accounts for the leap day at the end of years where
// y%4 == 3.
func EthiopianToJDN(year, month, day int) int {
	return 1724220 + 365*(year-1) + year/4 + 30*(month-1) + day
}

// JDNToEthiopian converts a Julian Day Number to an Ethiopian date.
func JDNToEthiopian(jdn int) Date {
	r := (jdn - ethiopianCycleOffset) % 1461
	n := (r % 365) + 365*(r/1460)
	year := 4*((jdn-ethiopianCycleOffset)/1461) + r/365 - r/1460
	month := n/30 + 1
	day := n%30 + 1
	return Date{Year: year, Month: month, Day: day}
}

// GregorianToJDN converts a Gregorian calendar date to a Julian Day Number.
func GregorianToJDN(year, month, day int) int {
	a := (14 - month) / 12
	y := year + 4800 - a
	m := month + 12*a - 3
	return day + (153*m+2)/5 + 365*y + y/4 - y/100 + y/400 - 32045
}

// JDNToGregorian converts a Julian Day Number to a Gregorian date.
func JDNToGregorian(jdn int) (year, month, day int) {
	a := jdn + 32044
	b := (4*a + 3) / 146097
	c := a - (146097*b)/4
	d := (4*c + 3) / 1461
	e := c - (1461*d)/4
	m := (5*e + 2) / 153
	day = e - (153*m+2)/5 + 1
	month = m + 3 - 12*(m/10)
	year = 100*b + d - 4800 + m/10
	return year, month, day
}

// WeekdayFromJDN returns the weekday for a Julian Day Number, Sunday = 0.
func WeekdayFromJDN(jdn int) int {
	return (jdn + 1) % 7
}

// FromGregorian converts a Gregorian date to the Ethiopian calendar.
func FromGregorian(year, month, day int) (Date, error) {
	if !ValidGregorian(year, month, day) {
		return Date{}, fmt.Errorf("invalid Gregorian date %04d-%02d-%02d", year, month, day)
	}
	return JDNToEthiopian(GregorianToJDN(year, month, day)), nil
}

// ToGregorian converts an Ethiopian date to the Gregorian calendar.
func (d Date) ToGregorian() (year, month, day int, err error) {
	if !d.Valid() {
		return 0, 0, 0, fmt.Errorf("invalid Ethiopian date %04d-%02d-%02d", d.Year, d.Month, d.Day)
	}
	year, month, day = JDNToGregorian(d.JDN())
	return year, month, day, nil
}

// ValidGregorian reports whether the given proleptic Gregorian date is valid.
func ValidGregorian(year, month, day int) bool {
	if year < 1 || year > 9999 || month < 1 || month > 12 || day < 1 {
		return false
	}
	return day <= daysInGregorianMonth(year, month)
}

func daysInGregorianMonth(year, month int) int {
	switch month {
	case 4, 6, 9, 11:
		return 30
	case 2:
		if isGregorianLeapYear(year) {
			return 29
		}
		return 28
	default:
		return 31
	}
}

func isGregorianLeapYear(year int) bool {
	return year%4 == 0 && (year%100 != 0 || year%400 == 0)
}
