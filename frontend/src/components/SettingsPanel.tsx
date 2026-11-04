import { useState } from "react";
import type { Labels } from "../lib/labels";
import type { Settings } from "../lib/types";
import { ArrowLeftIcon } from "./icons";

interface SettingsPanelProps {
  settings: Settings;
  labels: Labels;
  saving: boolean;
  saved: boolean;
  onChange(patch: Partial<Settings>): void;
  onBack(): void;
}

type DateFormatMode = "text" | "numeric" | "custom";

function formatMode(value: string): DateFormatMode {
  if (value === "text" || value === "numeric") return value;
  return "custom";
}

export function SettingsPanel({
  settings,
  labels,
  saving,
  saved,
  onChange,
  onBack,
}: SettingsPanelProps) {
  const mode = formatMode(settings.date_format);
  const [custom, setCustom] = useState(
    mode === "custom" ? settings.date_format : "{month} {day}, {year}",
  );

  function chooseFormat(next: DateFormatMode) {
    if (next === "custom") {
      const value =
        mode === "custom" ? settings.date_format : "{month} {day}, {year}";
      setCustom(value);
      onChange({ date_format: value });
    } else {
      onChange({ date_format: next });
    }
  }

  return (
    <section className="settings" aria-label={labels.settings}>
      <header className="settings__header">
        <button
          type="button"
          className="icon-button"
          onClick={onBack}
          aria-label={labels.calendarLabel}
          title={labels.calendarLabel}
        >
          <ArrowLeftIcon />
        </button>
        <h2>{labels.settings}</h2>
        <span className="settings__save" aria-live="polite">
          {saving ? labels.saving : saved ? labels.savedNow : ""}
        </span>
      </header>

      <div className="settings__body">
        <fieldset className="field">
          <legend>{labels.language}</legend>
          <div className="segmented">
            <button
              type="button"
              className={settings.language === "en" ? "is-active" : ""}
              aria-pressed={settings.language === "en"}
              onClick={() => onChange({ language: "en" })}
            >
              {labels.english}
            </button>
            <button
              type="button"
              className={settings.language === "am" ? "is-active" : ""}
              aria-pressed={settings.language === "am"}
              onClick={() => onChange({ language: "am" })}
            >
              {labels.amharic}
            </button>
          </div>
        </fieldset>

        <fieldset className="field">
          <legend>{labels.numerals}</legend>
          <div className="segmented">
            <button
              type="button"
              className={settings.numerals === "arabic" ? "is-active" : ""}
              aria-pressed={settings.numerals === "arabic"}
              onClick={() => onChange({ numerals: "arabic" })}
            >
              {labels.arabic}
            </button>
            <button
              type="button"
              className={settings.numerals === "geez" ? "is-active" : ""}
              aria-pressed={settings.numerals === "geez"}
              onClick={() => onChange({ numerals: "geez" })}
            >
              {labels.geez}
            </button>
          </div>
        </fieldset>

        <fieldset className="field">
          <legend>{labels.dateFormat}</legend>
          <div className="segmented segmented--three">
            <button
              type="button"
              className={mode === "text" ? "is-active" : ""}
              aria-pressed={mode === "text"}
              onClick={() => chooseFormat("text")}
            >
              {labels.text}
            </button>
            <button
              type="button"
              className={mode === "numeric" ? "is-active" : ""}
              aria-pressed={mode === "numeric"}
              onClick={() => chooseFormat("numeric")}
            >
              {labels.numeric}
            </button>
            <button
              type="button"
              className={mode === "custom" ? "is-active" : ""}
              aria-pressed={mode === "custom"}
              onClick={() => chooseFormat("custom")}
            >
              {labels.custom}
            </button>
          </div>
          {mode === "custom" ? (
            <input
              className="text-input"
              type="text"
              value={custom}
              aria-label={labels.customFormat}
              placeholder="{month} {day}, {year}"
              spellCheck={false}
              onChange={(event) => {
                setCustom(event.target.value);
                if (event.target.value.trim() !== "") {
                  onChange({ date_format: event.target.value });
                }
              }}
            />
          ) : null}
        </fieldset>

        <div className="toggles">
          <Toggle
            label={labels.showQen}
            checked={settings.show_qen}
            onChange={(value) => onChange({ show_qen: value })}
          />
          <Toggle
            label={labels.showAmete}
            checked={settings.show_amete_mihret}
            onChange={(value) => onChange({ show_amete_mihret: value })}
          />
          <Toggle
            label={labels.holidays}
            checked={settings.show_holidays}
            onChange={(value) => onChange({ show_holidays: value })}
          />
        </div>

        <fieldset className="field">
          <legend>{labels.theme}</legend>
          <div className="segmented segmented--three">
            {(["system", "light", "dark"] as const).map((theme) => (
              <button
                key={theme}
                type="button"
                className={settings.theme === theme ? "is-active" : ""}
                aria-pressed={settings.theme === theme}
                onClick={() => onChange({ theme })}
              >
                {labels[theme]}
              </button>
            ))}
          </div>
        </fieldset>

        <p className="settings__hint">{labels.saved}</p>
      </div>
    </section>
  );
}

function Toggle({
  label,
  checked,
  onChange,
}: {
  label: string;
  checked: boolean;
  onChange(value: boolean): void;
}) {
  return (
    <label className="toggle">
      <span>{label}</span>
      <input
        type="checkbox"
        checked={checked}
        onChange={(event) => onChange(event.target.checked)}
      />
      <span className="toggle__track" aria-hidden="true">
        <span className="toggle__thumb" />
      </span>
    </label>
  );
}
