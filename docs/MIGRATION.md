# ZemenBar → Zare migration plan

## 1. Audit of the original repository

ZemenBar is a macOS menu-bar application built with Tauri 2 (Rust) and
SvelteKit/Svelte 5. Its useful functionality lives in:

| Area | Original location | Notes |
| --- | --- | --- |
| Ethiopian ↔ Gregorian conversion | `src-tauri/src/lib.rs` (`EthiopianDate`, `ethiopic-calendar` crate) | Correct core conversion, but "today" is hard-coded to EAT (UTC+3). |
| Month view | `CalendarMonth::new` | 13 months, Pagume 5/6 days, first weekday, today flag. |
| Month and weekday names | `EthiopianDate` methods | English transliterations and Amharic names. |
| Ge'ez numerals | `EthiopianDate::to_geez_number` | Works for calendar-sized values; returns Arabic digits above 9,999. |
| Formatting | `refresh_tray_display`, Svelte component | Text/numeric, English/Amharic, optional ቀን and ዓ.ም. |
| Preferences | `AppSettings`, JSON in Tauri app-data | Language, numerals, format toggles, holiday categories. |
| Holidays | `lib.rs` | Fixed Ethiopian holidays, Orthodox movable feasts, Hijri-based observances. |
| Desktop integration | Tauri tray icon + NSPanel | macOS-only; not portable. |
| UI | `src/lib/EthiopianCalendar.svelte` | Calendar, month navigation, copy, settings, holiday list. |

The macOS tray, NSPanel positioning, launch agent, single-instance plugin and
Tauri window APIs have no place in a Linux application and will be removed.

## 2. What is preserved

- The Ethiopian calendar rules: 12 × 30-day months, Pagume with 5/6 days,
  leap year when `year % 4 == 3`.
- JDN-based conversion between Ethiopian and Gregorian dates.
- English month names (`Meskerem`, `Tikimt`, …) and Amharic names
  (`መስከረም`, `ጥቅምት`, …).
- Weekday names and correct weekday calculation.
- Ge'ez numeral conversion, corrected and generalised beyond 9,999.
- Text/numeric date formatting, English/Amharic, Arabic/Ge'ez numerals,
  optional ቀን and ዓ.ም.
- The useful preference set and the fixed + Orthodox movable holidays.
- The compact calendar interaction model: today, month navigation, copy,
  language/numeral/format preferences.

## 3. What is replaced

| Original | Replacement |
| --- | --- |
| Rust backend | Go standard-library backend, split into `internal/calendar`, `internal/config`, `internal/formatter`, `internal/waybar`, `internal/application`, `internal/api`. |
| Tauri runtime | No Tauri. |
| macOS tray item | Waybar custom module backed by `zare waybar` (one short-lived process). |
| NSPanel webview | Optional on-demand GTK 3 + WebKit2GTK 4.1 window (`zare gui`). |
| SvelteKit/Svelte | Vite + React + TypeScript, built to one self-contained HTML file. |
| Tauri app-data settings | `$XDG_CONFIG_HOME/zare/config.json` (fallback `~/.config/zare/config.json`). |
| `ethiopic-calendar` crate | In-repo, tested calendar package (no external dependency). |
| Hourly tray refresh | Waybar `interval` (documented default: 60 s); no daemon. |
| Hard-coded EAT | The user's local timezone, with an optional `timezone` setting. |

## 4. Target architecture

```
                    Waybar custom module
                    ┌──────────────────┐
                    │ zare waybar       │  short-lived process
                    │  → JSON           │  (text/tooltip/class)
                    └────────┬─────────┘
                             │ exec (on click)
                    ┌────────▼─────────┐
                    │ zare gui          │  short-lived process
                    │ GTK3 + WebKitGTK  │
                    │  loads index.html │
                    └────────┬─────────┘
                             │ WebKit script message bridge
                    ┌────────▼─────────┐
                    │ React + TS        │  static, no server
                    └────────┬─────────┘
                             │ JSON-RPC-ish messages
                    ┌────────▼─────────┐
                    │ Go calendar/config│
                    │ formatter/waybar  │
                    └──────────────────┘
```

Rules:

- The Waybar command never starts the GUI and never opens a socket.
- The GUI process exists only while the popup is open.
- The frontend contains no Ethiopian calendar algorithm. It requests dates,
  month data and formatting from Go through the documented bridge.
- The frontend is a single static HTML file, loaded from disk. No HTTP server.
- Configuration is a small JSON file. No database, no network.

## 5. Implementation milestones

1. **Core calendar in Go** — conversions, leap years, Pagume, weekdays,
   numerals, month view, holidays, tests.
2. **Formatting and Waybar** — localized templates, Ge'ez numerals,
   Waybar JSON, CLI `date`/`waybar`, tests.
3. **Configuration** — defaults, validation, atomic save, graceful corruption
   handling, `zare config`, tests.
4. **React frontend** — compact calendar, today card, navigation, copy,
   language/numeral/format/theme settings, static single-file build.
5. **Linux GUI integration** — GTK3 + WebKit2GTK 4.1 popup, embedded JS bridge,
   frontend discovery, close-on-Escape/focus-loss.
6. **Hyprland/Waybar packaging** — example module, style, keybinding, desktop
   entry, Makefile install/uninstall, documentation.
7. **Cleanup** — remove Tauri/Rust/SvelteKit files, old screenshots and lockfiles;
   update README, `.gitignore`, license metadata; keep MPL-2.0 and attribution.

## 6. Deliberate scope decisions

- **No Islamic holiday dates.** The original used a Hijri crate with
  calendar-dependent estimates. Eid dates depend on local moon sighting and the
  original data was approximate. To avoid publishing potentially wrong dates,
  Zare keeps the fixed Ethiopian holidays and the astronomically computable
  Orthodox movable feasts. This is documented in the README.
- **No daemon and no autostart helper.** Waybar's exec-once/startup behaviour
  is the natural startup mechanism; Hyprland users add a keybinding for the
  popup.
- **No custom URI scheme or local server.** The GUI loads a static file and
  communicates through WebKit's script-message handler.
- **No state-management library.** React local state is sufficient.
- **No fonts, icon packs or CSS frameworks.** The UI uses system fonts with
  Noto Sans Ethiopic as the Amharic preference.

## 7. Testing strategy

- Table-driven conversion tests with known boundary pairs, full round-trips
  over a multi-decade range, leap-year/Pagume cases and weekday checks.
- Ge'ez numeral tests including 0, 1, 23, 100, 1,000, 2,019, 10,000 and
  1,000,000.
- Formatter tests for English, Amharic, Arabic, Ge'ez, numeric, text and custom
  templates.
- Config load/save/corruption tests in a temporary XDG config directory.
- Waybar JSON validity and field tests.
- Frontend production build + TypeScript check.
- Manual Linux smoke test: run the built binary's Waybar command, validate JSON,
  open/close the GTK popup, check month navigation and persist a preference.
