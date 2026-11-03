package calendar

// NormalizeLanguage falls back to Amharic for unknown language identifiers.
func NormalizeLanguage(lang string) string {
	if lang == LangEnglish {
		return LangEnglish
	}
	return LangAmharic
}

// NormalizeNumerals falls back to Arabic numerals for unknown identifiers.
func NormalizeNumerals(numerals string) string {
	if numerals == NumeralsGeez {
		return NumeralsGeez
	}
	return NumeralsArabic
}

var englishMonths = [...]string{
	"", "Meskerem", "Tikimt", "Hidar", "Tahsas", "Tir", "Yekatit",
	"Megabit", "Miazia", "Ginbot", "Sene", "Hamle", "Nehase", "Pagume",
}

var amharicMonths = [...]string{
	"", "መስከረም", "ጥቅምት", "ኅዳር", "ታኅሣሥ", "ጥር", "የካቲት",
	"መጋቢት", "ሚያዝያ", "ግንቦት", "ሰኔ", "ሐምሌ", "ነሐሴ", "ጳጉሜ",
}

var englishWeekdays = [...]string{
	"Sunday", "Monday", "Tuesday", "Wednesday", "Thursday", "Friday", "Saturday",
}

var amharicWeekdays = [...]string{
	"እሁድ", "ሰኞ", "ማክሰኞ", "ረቡዕ", "ሐሙስ", "ዓርብ", "ቅዳሜ",
}

var englishWeekdayShort = [...]string{
	"Sun", "Mon", "Tue", "Wed", "Thu", "Fri", "Sat",
}

var amharicWeekdayShort = [...]string{
	"እሁድ", "ሰኞ", "ማክሰ", "ረቡዕ", "ሐሙስ", "ዓርብ", "ቅዳሜ",
}

var englishGregorianMonths = [...]string{
	"", "January", "February", "March", "April", "May", "June",
	"July", "August", "September", "October", "November", "December",
}

var amharicGregorianMonths = [...]string{
	"", "ጃንዩወሪ", "ፌብሩወሪ", "ማርች", "ኤፕሪል", "ሜይ", "ጁን",
	"ጁላይ", "ኦገስት", "ሴፕቴምበር", "ኦክቶበር", "ኖቬምበር", "ዲሴምበር",
}

// MonthName returns the localized Ethiopian month name.
func MonthName(month int, lang string) string {
	if month < 1 || month > 13 {
		return ""
	}
	if NormalizeLanguage(lang) == LangAmharic {
		return amharicMonths[month]
	}
	return englishMonths[month]
}

// WeekdayName returns the localized full weekday name.
func WeekdayName(weekday int, lang string) string {
	weekday %= 7
	if weekday < 0 {
		weekday += 7
	}
	if NormalizeLanguage(lang) == LangAmharic {
		return amharicWeekdays[weekday]
	}
	return englishWeekdays[weekday]
}

// WeekdayShortName returns the localized short weekday name.
func WeekdayShortName(weekday int, lang string) string {
	weekday %= 7
	if weekday < 0 {
		weekday += 7
	}
	if NormalizeLanguage(lang) == LangAmharic {
		return amharicWeekdayShort[weekday]
	}
	return englishWeekdayShort[weekday]
}

// GregorianMonthName returns the localized Gregorian month name.
func GregorianMonthName(month int, lang string) string {
	if month < 1 || month > 12 {
		return ""
	}
	if NormalizeLanguage(lang) == LangAmharic {
		return amharicGregorianMonths[month]
	}
	return englishGregorianMonths[month]
}

// Weekdays returns the localized weekday names, Sunday first.
func Weekdays(lang string) []string {
	out := make([]string, 7)
	for i := range out {
		out[i] = WeekdayName(i, lang)
	}
	return out
}
