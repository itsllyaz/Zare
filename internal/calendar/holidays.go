package calendar

import "sort"

// Holiday kinds mirror the categories used by the original ZemenBar.
const (
	HolidayNational   = "national"
	HolidayGovernment = "government"
	HolidayChristian  = "religious-christian"
)

// Holiday is a named observance attached to an Ethiopian day.
type Holiday struct {
	NameEN string `json:"name_en"`
	NameAM string `json:"name_am"`
	Kind   string `json:"kind"`
}

type fixedHoliday struct {
	month, day int
	holiday    Holiday
}

// Fixed Ethiopian holidays. The names are preserved from ZemenBar.
var fixedHolidays = []fixedHoliday{
	{1, 1, Holiday{"Enkutatash (New Year)", "እንቁጣጣሽ", HolidayNational}},
	{1, 17, Holiday{"Meskel", "መስቀል", HolidayChristian}},
	{3, 29, Holiday{"Nations, Nationalities and Peoples' Day", "የብሔር ብሔረሰቦች እና ሕዝቦች ቀን", HolidayGovernment}},
	{4, 29, Holiday{"Genna (Christmas)", "ገና", HolidayChristian}},
	{5, 11, Holiday{"Timket (Epiphany)", "ጥምቀት", HolidayChristian}},
	{6, 23, Holiday{"Adwa Victory Day", "የአድዋ ድል ቀን", HolidayGovernment}},
	{8, 23, Holiday{"International Workers' Day", "የሰራተኞች ቀን", HolidayGovernment}},
	{8, 27, Holiday{"Patriots' Victory Day", "የአርበኞች የድል ቀን", HolidayGovernment}},
	{9, 20, Holiday{"Derg Downfall Day", "ግንቦት 20", HolidayGovernment}},
}

type moveableHoliday struct {
	offsetDays int
	holiday    Holiday
}

// Orthodox movable feasts, relative to Fasika (Easter).
var moveableHolidays = []moveableHoliday{
	{-7, Holiday{"Hosanna (Palm Sunday)", "ሆሳዕና", HolidayChristian}},
	{-2, Holiday{"Siqlet (Good Friday)", "ስቅለት", HolidayChristian}},
	{0, Holiday{"Fasika (Easter)", "ፋሲካ", HolidayChristian}},
	{39, Holiday{"Erget (Ascension)", "ዕርገት", HolidayChristian}},
	{49, Holiday{"Peraklitos (Pentecost)", "ጰራቅሊጦስ", HolidayChristian}},
}

// FixedHolidays returns the fixed observances on an Ethiopian month/day.
func FixedHolidays(month, day int) []Holiday {
	var out []Holiday
	for _, f := range fixedHolidays {
		if f.month == month && f.day == day {
			out = append(out, f.holiday)
		}
	}
	return out
}

// OrthodoxEasterJDN returns the Julian Day Number of Orthodox Easter in the
// given Gregorian year, using the Julian (Meeus) algorithm and the Gregorian
// calendar correction.
func OrthodoxEasterJDN(gregorianYear int) int {
	a := gregorianYear % 4
	b := gregorianYear % 7
	c := gregorianYear % 19
	d := (19*c + 15) % 30
	e := (2*a + 4*b - d + 34) % 7
	month := (d + e + 114) / 31
	day := (d+e+114)%31 + 1
	shift := gregorianYear/100 - gregorianYear/400 - 2
	return GregorianToJDN(gregorianYear, month, day) + shift
}

// MonthHolidays returns the holidays in an Ethiopian month, indexed by day.
// It includes fixed holidays and the Orthodox movable feasts that fall inside
// the given Ethiopian year.
func MonthHolidays(year, month int) map[int][]Holiday {
	out := make(map[int][]Holiday)
	for _, f := range fixedHolidays {
		if f.month == month {
			out[f.day] = append(out[f.day], f.holiday)
		}
	}

	easter := OrthodoxEasterJDN(year + 8)
	for _, m := range moveableHolidays {
		date := JDNToEthiopian(easter + m.offsetDays)
		if date.Year == year && date.Month == month {
			out[date.Day] = append(out[date.Day], m.holiday)
		}
	}

	for day := range out {
		sort.Slice(out[day], func(i, j int) bool {
			return out[day][i].NameEN < out[day][j].NameEN
		})
	}
	return out
}

// Holidays returns all holidays on a single Ethiopian date.
func Holidays(year, month, day int) []Holiday {
	return MonthHolidays(year, month)[day]
}
