export type Language = "am" | "en";
export type Numerals = "arabic" | "geez";
export type Theme = "system" | "light" | "dark";

export interface Settings {
  language: Language;
  numerals: Numerals;
  date_format: string;
  show_qen: boolean;
  show_amete_mihret: boolean;
  theme: Theme;
  show_holidays: boolean;
  waybar_text: string;
  waybar_tooltip: string;
  timezone?: string;
}

export interface EthiopianDate {
  year: number;
  month: number;
  day: number;
}

export interface GregorianDate {
  year: number;
  month: number;
  day: number;
  weekday: number;
}

export interface TodayInfo {
  ethiopian: EthiopianDate;
  gregorian: GregorianDate;
  formatted: string;
  gregorian_formatted: string;
  weekday_en: string;
  weekday_am: string;
  month_en: string;
  month_am: string;
  iso: string;
}

export interface Holiday {
  name_en: string;
  name_am: string;
  kind: string;
}

export interface MonthDay {
  day: number;
  day_geez: string;
  weekday: number;
  is_today: boolean;
  holidays?: Holiday[];
}

export interface MonthData {
  year: number;
  year_geez: string;
  month: number;
  month_name_en: string;
  month_name_am: string;
  days_in_month: number;
  first_weekday: number;
  days: MonthDay[];
}

export interface Bootstrap {
  settings: Settings;
  today: TodayInfo;
  month: MonthData;
}

export interface SaveSettingsResult {
  settings: Settings;
  today: TodayInfo;
}
