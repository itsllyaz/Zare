import { useEffect, useState } from "react";
import { Calendar } from "./components/Calendar";
import { DateDisplay } from "./components/DateDisplay";
import { SettingsPanel } from "./components/SettingsPanel";
import { CalendarIcon, CloseIcon, GearIcon } from "./components/icons";
import { useZare } from "./hooks/useZare";
import { labels } from "./lib/labels";

export default function App() {
  const zare = useZare();
  const [panel, setPanel] = useState<"calendar" | "settings">("calendar");

  const language = zare.settings?.language ?? "am";
  const text = labels(language);

  useEffect(() => {
    const root = document.documentElement;
    root.dataset.theme = zare.settings?.theme ?? "system";
    root.lang = language === "am" ? "am" : "en";
  }, [language, zare.settings?.theme]);

  const ready = Boolean(
    zare.today && zare.month && zare.settings && zare.view,
  );

  return (
    <div className="app">
      <header className="app__bar">
        <div className="brand">
          <span className="brand__mark" aria-hidden="true">
            <CalendarIcon size={17} />
          </span>
          <span className="brand__name">ዛሬ</span>
          <span className="brand__latin">Zare</span>
        </div>
        <div className="app__actions">
          {ready ? (
            <button
              type="button"
              className={`icon-button${panel === "settings" ? " is-active" : ""}`}
              onClick={() =>
                setPanel((current) =>
                  current === "settings" ? "calendar" : "settings",
                )
              }
              aria-label={text.settings}
              title={text.settings}
              aria-pressed={panel === "settings"}
            >
              <GearIcon />
            </button>
          ) : null}
          <button
            type="button"
            className="icon-button"
            onClick={zare.close}
            aria-label={text.close}
            title={text.close}
          >
            <CloseIcon />
          </button>
        </div>
      </header>

      {zare.loading && !ready ? (
        <div className="state" role="status">
          <span className="spinner" aria-hidden="true" />
          <p>{text.loading}</p>
        </div>
      ) : null}

      {zare.error && !ready ? (
        <div className="state state--error" role="alert">
          <h2>{text.errorTitle}</h2>
          <p>{zare.error}</p>
        </div>
      ) : null}

      {zare.today && zare.settings && zare.view && panel === "settings" ? (
        <SettingsPanel
          settings={zare.settings}
          labels={text}
          saving={zare.saving}
          saved={zare.status === "saved"}
          onChange={zare.changeSettings}
          onBack={() => setPanel("calendar")}
        />
      ) : null}

      {zare.today && zare.month && zare.settings && zare.view &&
      panel === "calendar" ? (
        <main className={`content${zare.loading ? " is-busy" : ""}`}>
          <DateDisplay
            today={zare.today}
            labels={text}
            copied={zare.status === "copied"}
            onCopy={zare.copyDate}
          />
          <Calendar
            month={zare.month}
            settings={zare.settings}
            labels={text}
            selectedDay={zare.selectedDay}
            busy={zare.loading}
            onPrevious={zare.previousMonth}
            onNext={zare.nextMonth}
            onToday={zare.showToday}
            onSelect={zare.selectDay}
          />
        </main>
      ) : null}

      {zare.error && ready ? (
        <div className="toast toast--error" role="alert">
          {zare.error}
          <button type="button" onClick={() => window.location.reload()}>
            ⟳
          </button>
        </div>
      ) : null}

      {zare.status === "copyFailed" ? (
        <div className="toast" role="status">
          {text.copyFailed}
        </div>
      ) : null}
    </div>
  );
}
