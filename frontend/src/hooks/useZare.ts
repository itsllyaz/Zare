import { useCallback, useEffect, useRef, useState } from "react";
import { bridgeAvailable, call, notify } from "../lib/bridge";
import type {
  Bootstrap,
  MonthData,
  SaveSettingsResult,
  Settings,
  TodayInfo,
} from "../lib/types";

interface View {
  year: number;
  month: number;
}

interface ZareState {
  settings: Settings | null;
  today: TodayInfo | null;
  month: MonthData | null;
  view: View | null;
  selectedDay: number | null;
  loading: boolean;
  error: string | null;
  saving: boolean;
  status: string | null;
}

const SAVE_DELAY = 350;
const STATUS_DELAY = 1800;

export interface ZareApi extends ZareState {
  changeSettings(patch: Partial<Settings>): void;
  previousMonth(): void;
  nextMonth(): void;
  showToday(): void;
  selectDay(day: number): void;
  copyDate(): void;
  close(): void;
  dismissStatus(): void;
}

export function useZare(): ZareApi {
  const [state, setState] = useState<ZareState>({
    settings: null,
    today: null,
    month: null,
    view: null,
    selectedDay: null,
    loading: true,
    error: null,
    saving: false,
    status: null,
  });

  const settingsRef = useRef<Settings | null>(null);
  const viewRef = useRef<View | null>(null);
  const todayRef = useRef<TodayInfo | null>(null);
  const saveTimer = useRef<number | null>(null);
  const statusTimer = useRef<number | null>(null);
  const pendingSave = useRef<Settings | null>(null);
  const savePromise = useRef<Promise<void> | null>(null);

  useEffect(() => {
    settingsRef.current = state.settings;
    viewRef.current = state.view;
    todayRef.current = state.today;
  }, [state.settings, state.view, state.today]);

  const showStatus = useCallback((status: string) => {
    if (statusTimer.current !== null) {
      window.clearTimeout(statusTimer.current);
    }
    setState((current) => ({ ...current, status }));
    statusTimer.current = window.setTimeout(() => {
      setState((current) => ({ ...current, status: null }));
      statusTimer.current = null;
    }, STATUS_DELAY);
  }, []);

  const loadMonth = useCallback(async (year: number, month: number) => {
    const data = await call<MonthData>("month", { year, month });
    setState((current) => {
      const view = { year: data.year, month: data.month };
      return {
        ...current,
        month: data,
        view,
        selectedDay: monthSelection(current.selectedDay, data, current.today),
      };
    });
    return data;
  }, []);

  useEffect(() => {
    let cancelled = false;
    async function start() {
      if (!bridgeAvailable()) {
        setState((current) => ({
          ...current,
          loading: false,
          error:
            "Zare backend is not available. Start this window with `zare gui`.",
        }));
        return;
      }
      try {
        const boot = await call<Bootstrap>("bootstrap");
        if (cancelled) return;
        setState((current) => ({
          ...current,
          settings: boot.settings,
          today: boot.today,
          month: boot.month,
          view: { year: boot.month.year, month: boot.month.month },
          selectedDay: initialSelection(boot),
          loading: false,
          error: null,
        }));
      } catch (error) {
        if (cancelled) return;
        setState((current) => ({
          ...current,
          loading: false,
          error: error instanceof Error ? error.message : String(error),
        }));
      }
    }
    void start();
    return () => {
      cancelled = true;
      if (saveTimer.current !== null) {
        window.clearTimeout(saveTimer.current);
      }
      if (statusTimer.current !== null) {
        window.clearTimeout(statusTimer.current);
      }
    };
  }, []);

  const save = useCallback(
    async (next: Settings) => {
      try {
        const result = await call<SaveSettingsResult>("save_settings", next);
        setState((current) => ({
          ...current,
          settings: result.settings,
          today: result.today,
          saving: false,
        }));
        const view = viewRef.current;
        if (view) {
          await loadMonth(view.year, view.month);
        }
        showStatus("saved");
      } catch (error) {
        setState((current) => ({
          ...current,
          saving: false,
          error: error instanceof Error ? error.message : String(error),
        }));
      }
    },
    [loadMonth, showStatus],
  );

  const queueSave = useCallback(
    (next: Settings) => {
      const previous = savePromise.current ?? Promise.resolve();
      const current = previous.then(() => save(next));
      const tracked = current.finally(() => {
        if (savePromise.current === tracked) {
          savePromise.current = null;
        }
      });
      savePromise.current = tracked;
      return tracked;
    },
    [save],
  );

  const persist = useCallback(
    (next: Settings) => {
      pendingSave.current = next;
      if (saveTimer.current !== null) {
        window.clearTimeout(saveTimer.current);
      }
      setState((current) => ({ ...current, saving: true }));
      saveTimer.current = window.setTimeout(() => {
        saveTimer.current = null;
        const pending = pendingSave.current;
        if (!pending) return;
        pendingSave.current = null;
        void queueSave(pending);
      }, SAVE_DELAY);
    },
    [queueSave],
  );

  const changeSettings = useCallback(
    (patch: Partial<Settings>) => {
      const current = settingsRef.current;
      if (!current) return;
      const next = { ...current, ...patch };
      settingsRef.current = next;
      setState((prev) => ({ ...prev, settings: next, error: null }));
      persist(next);
    },
    [persist],
  );

  const move = useCallback(
    (delta: number) => {
      const view = viewRef.current;
      if (!view) return;
      let year = view.year;
      let month = view.month + delta;
      if (month < 1) {
        month = 13;
        year -= 1;
      } else if (month > 13) {
        month = 1;
        year += 1;
      }
      if (year < 1 || year > 9999) return;
      setState((current) => ({ ...current, loading: true }));
      void loadMonth(year, month)
        .catch((error: unknown) =>
          setState((current) => ({
            ...current,
            error: error instanceof Error ? error.message : String(error),
          })),
        )
        .finally(() =>
          setState((current) => ({ ...current, loading: false })),
        );
    },
    [loadMonth],
  );

  const previousMonth = useCallback(() => move(-1), [move]);
  const nextMonth = useCallback(() => move(1), [move]);

  const showToday = useCallback(() => {
    const today = todayRef.current;
    if (!today) return;
    setState((current) => ({ ...current, loading: true }));
    void loadMonth(today.ethiopian.year, today.ethiopian.month)
      .catch((error: unknown) =>
        setState((current) => ({
          ...current,
          error: error instanceof Error ? error.message : String(error),
        })),
      )
      .finally(() =>
        setState((current) => ({ ...current, loading: false })),
      );
  }, [loadMonth]);

  const selectDay = useCallback((day: number) => {
    setState((current) => ({ ...current, selectedDay: day }));
  }, []);

  const copyDate = useCallback(() => {
    const today = todayRef.current;
    if (!today) return;
    call<{ ok: boolean }>("copy", { text: today.formatted })
      .then(() => showStatus("copied"))
      .catch(() => showStatus("copyFailed"));
  }, [showStatus]);

  const close = useCallback(() => {
    void (async () => {
      if (saveTimer.current !== null) {
        window.clearTimeout(saveTimer.current);
        saveTimer.current = null;
      }
      const pending = pendingSave.current;
      if (pending) {
        pendingSave.current = null;
        await queueSave(pending);
      } else if (savePromise.current) {
        await savePromise.current;
      }
      notify("close");
    })();
  }, [queueSave]);

  const dismissStatus = useCallback(() => {
    if (statusTimer.current !== null) {
      window.clearTimeout(statusTimer.current);
      statusTimer.current = null;
    }
    setState((current) => ({ ...current, status: null }));
  }, []);

  return {
    ...state,
    changeSettings,
    previousMonth,
    nextMonth,
    showToday,
    selectDay,
    copyDate,
    close,
    dismissStatus,
  };
}

function initialSelection(boot: Bootstrap): number {
  const { today, month } = boot;
  if (
    today.ethiopian.year === month.year &&
    today.ethiopian.month === month.month
  ) {
    return today.ethiopian.day;
  }
  return 1;
}

function monthSelection(
  current: number | null,
  month: MonthData,
  today: TodayInfo | null,
): number {
  if (current !== null && current >= 1 && current <= month.days_in_month) {
    return current;
  }
  if (
    today &&
    today.ethiopian.year === month.year &&
    today.ethiopian.month === month.month
  ) {
    return today.ethiopian.day;
  }
  return 1;
}
