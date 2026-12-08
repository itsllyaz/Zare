# Zare · ዛሬ

**The Ethiopian date, always at a glance.**

Zare is a small Ethiopian calendar for Linux desktops, with first-class support
for Hyprland and Waybar. It shows today's Ethiopian date in your status bar and
opens a compact GTK/WebKit calendar when you click it.

Zare is a Linux-first rewrite of
[ZemenBar](https://github.com/yafetgetachew/zemenbar). The Rust/Tauri/SvelteKit
stack was replaced with Go, React and TypeScript. There is no Electron, no Tauri
runtime, no permanent HTTP server, no database and no network access.

[![XERJ Corpus Hub Contributor](https://hub.xerj.org/contributors/itsllyaz/badge.svg)](https://hub.xerj.org/contributors/itsllyaz)

![Zare calendar](docs/images/calendar.png)

## Features

- Ethiopian date in Waybar through a native custom module.
- Gregorian ↔ Ethiopian conversion with tested leap years and Pagume.
- 13-month calendar with correct month lengths and weekday placement.
- English and Amharic interfaces.
- Arabic and Ge'ez numerals, including values above 1,000.
- Text, numeric and custom-template date formats.
- Optional `ቀን` and `ዓ.ም.` suffixes.
- Fixed Ethiopian holidays and Orthodox movable feasts.
- Compact calendar popup with month navigation and a today indicator.
- Copy the current Ethiopian date to the clipboard.
- Preferences stored locally in JSON and saved automatically.
- Dark, light and system themes.
- Optional timezone override; local time is used by default.
- CLI usable without Waybar or Hyprland.

![Zare settings](docs/images/settings.png)

## Requirements

Runtime:

- Linux with GTK 3 and WebKit2GTK 4.1 for the popup.
- Waybar for the status-bar module (optional).
- `wl-clipboard` on Wayland, or `xclip`/`xsel` on X11, for clipboard support.

Build:

- Go 1.23 or newer.
- Node.js 20 or newer and npm.
- A C compiler and the GTK/WebKit development headers.

### Arch Linux

```sh
sudo pacman -S --needed go nodejs npm gtk3 webkit2gtk-4.1 \
  noto-fonts wl-clipboard
```

### Debian / Ubuntu

```sh
sudo apt install build-essential golang-go nodejs npm \
  libgtk-3-dev libwebkit2gtk-4.1-dev \
  fonts-noto-core wl-clipboard
```

### Fedora

```sh
sudo dnf install gcc golang nodejs npm \
  gtk3-devel webkit2gtk4.1-devel \
  google-noto-sans-ethiopic-fonts wl-clipboard
```

## Build and install

```sh
git clone https://github.com/itsllyaz/zare.git zare
cd zare
make
sudo make install
```

`make` builds the React frontend into a single self-contained
`build/index.html`, builds the Go binary, and places both in `build/`. The
default installation prefix is `/usr/local`; override it with `PREFIX`:

```sh
make
sudo make install PREFIX=/usr
```

Uninstall:

```sh
sudo make uninstall
```

To build only the CLI and Waybar command without GTK/WebKit:

```sh
CGO_ENABLED=0 go build -o build/zare ./cmd/zare
```

## Waybar

Add the module to `~/.config/waybar/config.jsonc`:

```jsonc
"custom/zare": {
  "exec": "zare waybar",
  "return-type": "json",
  "interval": 60,
  "tooltip": true,
  "format": "{}",
  "on-click": "zare gui"
}
```

Then add `"custom/zare"` to `modules-right` (or `modules-left`). A complete
example is in [`contrib/waybar/config.jsonc`](contrib/waybar/config.jsonc), and
matching styles are in [`contrib/waybar/style.css`](contrib/waybar/style.css).

`zare waybar` prints one JSON object:

```json
{
  "text": "ጥቅምት 25",
  "tooltip": "ረቡዕ, 4 ኖቬምበር 2026 | ጥቅምት 25, 2019",
  "class": "ethiopian-calendar",
  "alt": "Tikimt 25"
}
```

The date is calculated every time the command runs. If execution fails, Zare
still emits valid JSON with an error class so Waybar does not break. The module
does not start the GUI; the popup starts only when you click it.

For other status bars, use `zare waybar --plain` to print only the text.

## Hyprland

For Hyprland 0.57+ (Lua configuration), add
[`contrib/hypr/zare.lua`](contrib/hypr/zare.lua):

```lua
hl.bind("SUPER + C", hl.dsp.exec_cmd("zare gui"))

hl.window_rule({
  match = { class = "zare" },
  float = true,
  size = { 390, 580 },
  center = true,
})
```

For older Hyprland versions using `hyprland.conf`, see
[`contrib/hypr/zare.conf`](contrib/hypr/zare.conf):

```ini
bind = SUPER, C, exec, zare gui
windowrulev2 = float, class:^(zare)$
windowrulev2 = size 390 580, class:^(zare)$
windowrulev2 = center, class:^(zare)$
```

The popup closes with `Escape`, the close button, or when it loses focus.

## CLI

```sh
zare date                            # today's Ethiopian date
zare date --lang en                  # English
zare date --numerals geez            # Ge'ez numerals
zare date --format numeric           # DD/MM/YYYY
zare date --json                     # full date payload

zare calendar                        # current month
zare calendar --year 2015 --month 13 # Pagume
zare calendar --json

zare convert --gregorian 2026-11-04
zare convert --ethiopian 2019-02-25

zare waybar                          # Waybar JSON
zare waybar --plain                  # text only
zare waybar --text '{month} {day} {year}'

zare gui                             # open the popup
zare config show
zare config path
zare config keys
zare config set language en
zare config set numerals geez
zare config set date_format numeric
zare config set timezone Africa/Addis_Ababa
zare config reset
```

Common date options: `--lang am|en`, `--numerals arabic|geez`,
`--format text|numeric|TEMPLATE`, `--tz ZONE`.

## Configuration

The configuration lives at `$XDG_CONFIG_HOME/zare/config.json`, normally
`~/.config/zare/config.json`. A missing file uses defaults. A malformed file is
reported on stderr and falls back to defaults instead of preventing startup.

```json
{
  "language": "am",
  "numerals": "arabic",
  "date_format": "text",
  "show_qen": true,
  "show_amete_mihret": true,
  "theme": "system",
  "show_holidays": true,
  "waybar_text": "{month} {day}",
  "waybar_tooltip": "{gregorian_weekday}, {gregorian_date} | {month} {day}, {year}",
  "timezone": ""
}
```

| Key | Values |
| --- | --- |
| `language` | `am`, `en` |
| `numerals` | `arabic`, `geez` |
| `date_format` | `text`, `numeric`, or a template |
| `show_qen` | `true`, `false` |
| `show_amete_mihret` | `true`, `false` |
| `theme` | `system`, `light`, `dark` |
| `show_holidays` | `true`, `false` |
| `waybar_text` | template |
| `waybar_tooltip` | template |
| `timezone` | IANA zone such as `Africa/Addis_Ababa`, or empty for local time |

Template tokens:

```text
{year} {month} {day} {weekday} {qen} {am} {date}
{gregorian_weekday} {gregorian_date} {gyear} {gmonth} {gday} {iso}
```

`ZARE_CONFIG_DIR` overrides the configuration directory. `ZARE_FRONTEND`
points the GUI at a different `index.html` or a development URL.

## Development

```sh
make backend          # Go binary in build/zare
make frontend         # React build in frontend/dist
make                  # both, plus build/index.html
make test             # Go tests
make vet              # go vet
make check            # vet, tests and frontend type check
```

Frontend development with live reload:

```sh
# terminal 1
cd frontend
npm install
npm run dev

# terminal 2
make backend
./build/zare gui --url http://localhost:5173
```

The frontend is intentionally small. It contains no Ethiopian calendar
algorithm; all dates, months, numerals and formatted strings come from Go over a
tiny JSON bridge. The production build is inlined into one HTML file, which
WebKit loads from disk. No server is started at runtime.

### Project layout

```text
cmd/zare/              CLI entry point and GUI wiring
internal/calendar/     JDN conversion, leap years, months, holidays, numerals
internal/formatter/    text, numeric and template formatting
internal/config/       XDG JSON configuration
internal/waybar/       Waybar JSON output
internal/application/  configuration + time + calendar wiring
internal/api/          JSON bridge used by the frontend
internal/gui/          optional GTK 3 + WebKit2GTK 4.1 popup (CGO)
internal/clipboard/    wl-copy / xclip / xsel integration
frontend/              React + TypeScript interface
contrib/               Waybar, Hyprland and desktop-entry examples
docs/MIGRATION.md      migration notes and architecture decisions
```

### Calendar notes

- Ethiopian leap years are those where `year % 4 == 3`; Pagume has six days in
  those years.
- Weekdays and month placement are derived from Julian Day Number conversions.
- The default timezone is the system local timezone. This matters around
  midnight: the Ethiopian date follows the configured local date.
- Fixed Ethiopian holidays and Orthodox movable feasts are included. Islamic
  observances are not included because their dates depend on local moon
  sighting and the original approximate data would be misleading.

## Testing

```sh
go test ./...
go vet ./...
cd frontend && npm run typecheck && npm run build
```

The test suite covers Gregorian/Ethiopian conversion boundaries, leap years,
Pagume, Ge'ez numerals, English and Amharic formatting, configuration loading
and saving, the JSON bridge and Waybar output.

## Credits

Zare is derived from [ZemenBar](https://github.com/yafetgetachew/zemenbar) by
Yafet Getachew and contributors. ZemenBar was inspired by
[EthCal](https://github.com/dagimg-dot/EthCal) by Dagim G. Astatkie and used the
[`ethiopic-calendar`](https://github.com/frectonz/ethiopic-calendar) crate by
Frectonz. See [NOTICE](NOTICE) for details.

## License

Mozilla Public License 2.0. See [LICENSE](LICENSE).

Zare is an independent project and is not affiliated with the original
ZemenBar maintainers.
