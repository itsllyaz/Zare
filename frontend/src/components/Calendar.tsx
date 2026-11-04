import { WEEKDAYS, type Labels } from "../lib/labels";
import type { Holiday, MonthData, Settings } from "../lib/types";
import { ArrowLeftIcon, ArrowRightIcon } from "./icons";

interface CalendarProps {
  month: MonthData;
  settings: Settings;
  labels: Labels;
  selectedDay: number | null;
  busy: boolean;
  onPrevious(): void;
  onNext(): void;
  onToday(): void;
  onSelect(day: number): void;
}

export function Calendar({
  month,
  settings,
  labels,
  selectedDay,
  busy,
  onPrevious,
  onNext,
  onToday,
  onSelect,
}: CalendarProps) {
  const monthName =
    settings.language === "am" ? month.month_name_am : month.month_name_en;
  const year =
    settings.numerals === "geez" ? month.year_geez : String(month.year);
  const selected = month.days.find((day) => day.day === selectedDay);
  const holidays = selected?.holidays ?? [];
  const hasHolidayMonth = month.days.some(
    (day) => day.holidays && day.holidays.length > 0,
  );
  const selectedWeekday =
    selected !== undefined
      ? WEEKDAYS[settings.language][selected.weekday]
      : "";

  return (
    <section className="calendar" aria-label={labels.calendarLabel}>
      <div className="calendar__bar">
        <button
          type="button"
          className="icon-button"
          onClick={onPrevious}
          aria-label={labels.previousMonth}
          title={labels.previousMonth}
          disabled={busy || month.month === 1}
        >
          <ArrowLeftIcon />
        </button>
        <div className="calendar__title">
          <span className="calendar__month">{monthName}</span>
          <span className="calendar__year">{year}</span>
        </div>
        <button
          type="button"
          className="icon-button"
          onClick={onNext}
          aria-label={labels.nextMonth}
          title={labels.nextMonth}
          disabled={busy || month.month === 13}
        >
          <ArrowRightIcon />
        </button>
      </div>

      <div className="calendar__weekdays" aria-hidden="true">
        {WEEKDAYS[settings.language].map((day) => (
          <span key={day} className="calendar__weekday">
            {day}
          </span>
        ))}
      </div>

      <div className="calendar__grid" role="grid">
        {Array.from({ length: month.first_weekday }, (_, index) => (
          <span key={`blank-${index}`} className="calendar__blank" />
        ))}
        {month.days.map((day) => {
          const hasHoliday = Boolean(day.holidays && day.holidays.length > 0);
          const isSelected = day.day === selectedDay;
          const classes = [
            "calendar__day",
            day.is_today ? "is-today" : "",
            isSelected ? "is-selected" : "",
            hasHoliday && settings.show_holidays ? "has-holiday" : "",
          ]
            .filter(Boolean)
            .join(" ");
          return (
            <button
              key={day.day}
              type="button"
              role="gridcell"
              className={classes}
              onClick={() => onSelect(day.day)}
              aria-pressed={isSelected}
              aria-label={dayLabel(
                day.day,
                monthName,
                year,
                day.holidays,
                settings.language,
              )}
            >
              <span className="calendar__daynumber">
                {settings.numerals === "geez"
                  ? day.day_geez
                  : String(day.day)}
              </span>
              {hasHoliday && settings.show_holidays ? (
                <span className="calendar__dot" aria-hidden="true" />
              ) : null}
            </button>
          );
        })}
      </div>

      <div className="calendar__details">
        <div className="calendar__selection">
          <span className="calendar__selection-date">
            {selectedWeekday}
            {selectedWeekday ? " · " : ""}
            {monthName} {selectedDay ?? ""}
          </span>
          <div className="calendar__selection-holidays" aria-live="polite">
            {settings.show_holidays ? (
              holidays.length > 0 ? (
                holidays.map((holiday) => (
                  <HolidayChip
                    key={holiday.name_en + holiday.kind}
                    holiday={holiday}
                    language={settings.language}
                  />
                ))
              ) : (
                <span className="calendar__selection-empty">
                  {hasHolidayMonth
                    ? labels.noHolidayDay
                    : labels.noHolidays}
                </span>
              )
            ) : null}
          </div>
        </div>
        <button type="button" className="text-button" onClick={onToday}>
          {labels.todayButton}
        </button>
      </div>
    </section>
  );
}

function HolidayChip({
  holiday,
  language,
}: {
  holiday: Holiday;
  language: Settings["language"];
}) {
  return (
    <span className={`holiday holiday--${holiday.kind}`}>
      <span className="holiday__dot" aria-hidden="true" />
      {language === "am" ? holiday.name_am : holiday.name_en}
    </span>
  );
}

function dayLabel(
  day: number,
  month: string,
  year: string,
  holidays: Holiday[] | undefined,
  language: Settings["language"],
): string {
  const names = (holidays ?? [])
    .map((holiday) =>
      language === "am" ? holiday.name_am : holiday.name_en,
    )
    .join(", ");
  const base = `${month} ${day}, ${year}`;
  return names ? `${base}: ${names}` : base;
}
