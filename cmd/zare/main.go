// Command zare is a minimal Ethiopian calendar utility for Linux desktops.
package main

import (
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/yafetgetachew/zare/internal/api"
	"github.com/yafetgetachew/zare/internal/application"
	"github.com/yafetgetachew/zare/internal/calendar"
	"github.com/yafetgetachew/zare/internal/clipboard"
	"github.com/yafetgetachew/zare/internal/config"
	"github.com/yafetgetachew/zare/internal/formatter"
	"github.com/yafetgetachew/zare/internal/gui"
	"github.com/yafetgetachew/zare/internal/waybar"
)

var version = "0.1.0"

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}

	var err error
	switch os.Args[1] {
	case "date":
		err = runDate(os.Args[2:])
	case "waybar":
		if waybarErr := runWaybar(os.Args[2:]); waybarErr != nil {
			// Keep Waybar useful even if the command fails: emit a valid JSON
			// object and report the error on stderr only.
			_ = json.NewEncoder(os.Stdout).Encode(waybar.Output{
				Text:    "—",
				Tooltip: "Zare: " + waybarErr.Error(),
				Class:   waybar.Class + " error",
			})
			fmt.Fprintln(os.Stderr, "zare:", waybarErr)
		}
	case "calendar", "cal":
		err = runCalendar(os.Args[2:])
	case "convert":
		err = runConvert(os.Args[2:])
	case "config":
		err = runConfig(os.Args[2:])
	case "gui":
		err = runGUI(os.Args[2:])
	case "version", "--version", "-v":
		fmt.Printf("zare %s\n", version)
	case "help", "--help", "-h":
		usage()
	default:
		fmt.Fprintf(os.Stderr, "zare: unknown command %q\n\n", os.Args[1])
		usage()
		os.Exit(2)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "zare:", err)
		os.Exit(1)
	}
}

func usage() {
	fmt.Fprint(os.Stderr, `Zare — ዛሬ — Ethiopian calendar for Linux

Usage:
  zare date [options]                 Print today's Ethiopian date
  zare waybar [options]               Print Waybar custom-module JSON
  zare calendar [options]             Print a month view
  zare convert --gregorian DATE       Convert Gregorian -> Ethiopian
  zare convert --ethiopian DATE       Convert Ethiopian -> Gregorian
  zare config [show|path|keys|set KEY VALUE|reset]
  zare gui [--url URL]                Open the calendar popup
  zare version

Common options:
  --lang am|en                        Language override
  --numerals arabic|geez              Numeral override
  --format text|numeric|TEMPLATE      Ethiopian date format
  --tz ZONE                           Timezone (default: local)

Date/months accept YYYY-MM-DD. The configuration lives in
$XDG_CONFIG_HOME/zare/config.json (normally ~/.config/zare/config.json).

Templates support:
  {year} {month} {day} {weekday} {qen} {am} {date}
  {gregorian_weekday} {gregorian_date} {gyear} {gmonth} {gday} {iso}
`)
}

type commonFlags struct {
	lang     string
	numerals string
	format   string
	tz       string
}

func addCommonFlags(fs *flag.FlagSet, cf *commonFlags) {
	fs.StringVar(&cf.lang, "lang", "", "language: am or en")
	fs.StringVar(&cf.numerals, "numerals", "", "numerals: arabic or geez")
	fs.StringVar(&cf.format, "format", "", "date format: text, numeric or a template")
	fs.StringVar(&cf.tz, "tz", "", "timezone, e.g. Africa/Addis_Ababa")
}

func (cf commonFlags) apply(cfg config.Config) config.Config {
	if cf.lang != "" {
		cfg.Language = cf.lang
	}
	if cf.numerals != "" {
		cfg.Numerals = cf.numerals
	}
	if cf.format != "" {
		cfg.DateFormat = cf.format
	}
	if cf.tz != "" {
		cfg.Timezone = cf.tz
	}
	return cfg.Normalized()
}

func loadConfig() config.Config {
	cfg, err := config.Load()
	if err != nil {
		fmt.Fprintln(os.Stderr, "zare: warning:", err)
	}
	return cfg
}

func writeJSON(v any) error {
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	return enc.Encode(v)
}

func runDate(args []string) error {
	fs := flag.NewFlagSet("date", flag.ContinueOnError)
	var cf commonFlags
	addCommonFlags(fs, &cf)
	jsonOut := fs.Bool("json", false, "output JSON")
	if err := fs.Parse(args); err != nil {
		return err
	}

	cfg := cf.apply(loadConfig())
	if *jsonOut {
		return writeJSON(api.New(cfg).Date())
	}
	app := application.New(cfg)
	d, g := app.Today()
	fmt.Println(formatter.FormatDate(d, g, app.Options()))
	return nil
}

func runWaybar(args []string) error {
	fs := flag.NewFlagSet("waybar", flag.ContinueOnError)
	var cf commonFlags
	addCommonFlags(fs, &cf)
	plain := fs.Bool("plain", false, "print only the text (for other status bars)")
	textFormat := fs.String("text", "", "override waybar_text template")
	tooltipFormat := fs.String("tooltip", "", "override waybar_tooltip template")
	if err := fs.Parse(args); err != nil {
		return err
	}

	cfg := cf.apply(loadConfig())
	if *textFormat != "" {
		cfg.WaybarText = *textFormat
	}
	if *tooltipFormat != "" {
		cfg.WaybarTooltip = *tooltipFormat
	}
	cfg = cfg.Normalized()

	app := application.New(cfg)
	out := app.Waybar()
	if *plain {
		fmt.Println(out.Text)
		return nil
	}
	return json.NewEncoder(os.Stdout).Encode(out)
}

func runCalendar(args []string) error {
	fs := flag.NewFlagSet("calendar", flag.ContinueOnError)
	var cf commonFlags
	addCommonFlags(fs, &cf)
	year := fs.Int("year", 0, "Ethiopian year")
	month := fs.Int("month", 0, "Ethiopian month (1-13)")
	jsonOut := fs.Bool("json", false, "output JSON")
	if err := fs.Parse(args); err != nil {
		return err
	}

	cfg := cf.apply(loadConfig())
	app := application.New(cfg)
	today, _ := app.Today()
	if *year == 0 {
		*year = today.Year
	}
	if *month == 0 {
		*month = today.Month
	}
	m, err := calendar.BuildMonth(*year, *month, today)
	if err != nil {
		return err
	}
	if *jsonOut {
		return writeJSON(m)
	}
	printCalendar(m, cfg)
	return nil
}

func printCalendar(m calendar.Month, cfg config.Config) {
	lang := cfg.Language
	numerals := cfg.Numerals
	fmt.Printf("%s %s\n\n", calendar.MonthName(m.Month, lang), calendar.Number(m.Year, numerals))
	for i := 0; i < 7; i++ {
		fmt.Printf("%5s", calendar.WeekdayShortName(i, lang))
	}
	fmt.Println()
	for i := 0; i < m.FirstWeekday; i++ {
		fmt.Printf("%5s", "")
	}
	for i, day := range m.Days {
		label := calendar.Number(day.Day, numerals)
		if day.IsToday {
			label = "[" + label + "]"
		}
		fmt.Printf("%5s", label)
		if (m.FirstWeekday+i+1)%7 == 0 {
			fmt.Println()
		}
	}
	if (m.FirstWeekday+len(m.Days))%7 != 0 {
		fmt.Println()
	}
}

type gregorianDate struct {
	Year  int `json:"year"`
	Month int `json:"month"`
	Day   int `json:"day"`
}

type convertResult struct {
	Ethiopian          calendar.Date `json:"ethiopian"`
	Gregorian          gregorianDate `json:"gregorian"`
	FormattedEthiopian string        `json:"formatted_ethiopian"`
	FormattedGregorian string        `json:"formatted_gregorian"`
}

func runConvert(args []string) error {
	fs := flag.NewFlagSet("convert", flag.ContinueOnError)
	var cf commonFlags
	addCommonFlags(fs, &cf)
	gregorian := fs.String("gregorian", "", "Gregorian date YYYY-MM-DD")
	ethiopian := fs.String("ethiopian", "", "Ethiopian date YYYY-MM-DD")
	jsonOut := fs.Bool("json", false, "output JSON")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if (*gregorian == "") == (*ethiopian == "") {
		return errors.New("provide exactly one of --gregorian or --ethiopian")
	}

	cfg := cf.apply(loadConfig())
	opts := formatter.Options{
		Language:        cfg.Language,
		Numerals:        cfg.Numerals,
		DateFormat:      cfg.DateFormat,
		ShowQen:         cfg.ShowQen,
		ShowAmeteMihret: cfg.ShowAmeteMihret,
	}

	var e calendar.Date
	var gy, gm, gd int
	var err error
	if *gregorian != "" {
		gy, gm, gd, err = parseGregorian(*gregorian)
		if err != nil {
			return err
		}
		e, err = calendar.FromGregorian(gy, gm, gd)
		if err != nil {
			return err
		}
	} else {
		e, err = parseEthiopian(*ethiopian)
		if err != nil {
			return err
		}
		gy, gm, gd, err = e.ToGregorian()
		if err != nil {
			return err
		}
	}
	g := time.Date(gy, time.Month(gm), gd, 0, 0, 0, 0, time.UTC)

	if *jsonOut {
		return writeJSON(convertResult{
			Ethiopian:          e,
			Gregorian:          gregorianDate{Year: gy, Month: gm, Day: gd},
			FormattedEthiopian: formatter.FormatDate(e, g, opts),
			FormattedGregorian: formatter.FormatGregorian(g, opts),
		})
	}
	fmt.Printf("%04d-%02d-%02d ↔ %04d-%02d-%02d (%s)\n",
		gy, gm, gd, e.Year, e.Month, e.Day, formatter.FormatDate(e, g, opts))
	return nil
}

func parseGregorian(value string) (int, int, int, error) {
	parts := strings.Split(strings.TrimSpace(value), "-")
	if len(parts) != 3 {
		return 0, 0, 0, fmt.Errorf("invalid Gregorian date %q (expected YYYY-MM-DD)", value)
	}
	year, err1 := strconv.Atoi(parts[0])
	month, err2 := strconv.Atoi(parts[1])
	day, err3 := strconv.Atoi(parts[2])
	if err1 != nil || err2 != nil || err3 != nil || !calendar.ValidGregorian(year, month, day) {
		return 0, 0, 0, fmt.Errorf("invalid Gregorian date %q", value)
	}
	return year, month, day, nil
}

func parseEthiopian(value string) (calendar.Date, error) {
	parts := strings.Split(strings.TrimSpace(value), "-")
	if len(parts) != 3 {
		return calendar.Date{}, fmt.Errorf("invalid Ethiopian date %q (expected YYYY-MM-DD)", value)
	}
	year, err1 := strconv.Atoi(parts[0])
	month, err2 := strconv.Atoi(parts[1])
	day, err3 := strconv.Atoi(parts[2])
	d := calendar.Date{Year: year, Month: month, Day: day}
	if err1 != nil || err2 != nil || err3 != nil || !d.Valid() {
		return calendar.Date{}, fmt.Errorf("invalid Ethiopian date %q", value)
	}
	return d, nil
}

func runConfig(args []string) error {
	fs := flag.NewFlagSet("config", flag.ContinueOnError)
	if err := fs.Parse(args); err != nil {
		return err
	}
	rest := fs.Args()
	sub := "show"
	if len(rest) > 0 {
		sub = rest[0]
		rest = rest[1:]
	}

	switch sub {
	case "show":
		cfg, err := config.Load()
		if err != nil {
			fmt.Fprintln(os.Stderr, "zare: warning:", err)
		}
		return writeJSON(cfg)
	case "path":
		path, err := config.DefaultPath()
		if err != nil {
			return err
		}
		fmt.Println(path)
		return nil
	case "keys":
		for _, key := range config.Keys() {
			fmt.Println(key)
		}
		return nil
	case "set":
		if len(rest) != 2 {
			return errors.New("usage: zare config set KEY VALUE")
		}
		cfg, err := config.Load()
		if err != nil {
			fmt.Fprintln(os.Stderr, "zare: warning:", err)
		}
		cfg, err = config.Set(cfg, rest[0], rest[1])
		if err != nil {
			return err
		}
		if err := config.Save(cfg); err != nil {
			return err
		}
		return writeJSON(cfg)
	case "reset":
		cfg := config.Defaults()
		if err := config.Save(cfg); err != nil {
			return err
		}
		return writeJSON(cfg)
	default:
		return fmt.Errorf("unknown config command %q (try show, path, keys, set, reset)", sub)
	}
}

func runGUI(args []string) error {
	fs := flag.NewFlagSet("gui", flag.ContinueOnError)
	devURL := fs.String("url", "", "development frontend URL (for example http://localhost:5173)")
	if err := fs.Parse(args); err != nil {
		return err
	}

	cfg := loadConfig()
	service := api.New(cfg)
	service.Copy = func(text string) error {
		if err := clipboard.Copy(text); err == nil {
			return nil
		}
		return gui.SetClipboard(text)
	}

	uri := *devURL
	if uri == "" {
		var err error
		uri, err = findFrontend()
		if err != nil {
			return err
		}
	} else if !strings.HasPrefix(uri, "http://") && !strings.HasPrefix(uri, "https://") {
		return fmt.Errorf("--url must start with http:// or https://")
	}

	handler := func(message string) {
		var req struct {
			ID     int             `json:"id"`
			Method string          `json:"method"`
			Params json.RawMessage `json:"params"`
		}
		if err := json.Unmarshal([]byte(message), &req); err != nil {
			return
		}
		if req.Method == "close" {
			gui.Close()
			return
		}
		data, err := service.Handle(req.Method, req.Params)
		gui.Respond(req.ID, data, err)
	}

	return gui.Run(uri, 390, 580, handler)
}

func findFrontend() (string, error) {
	var candidates []string
	if path := os.Getenv("ZARE_FRONTEND"); path != "" {
		if strings.HasPrefix(path, "http://") || strings.HasPrefix(path, "https://") || strings.HasPrefix(path, "file://") {
			return path, nil
		}
		candidates = append(candidates, path)
	}
	if exe, err := os.Executable(); err == nil {
		dir := filepath.Dir(exe)
		candidates = append(candidates,
			filepath.Join(dir, "index.html"),
			filepath.Join(dir, "..", "share", "zare", "index.html"),
		)
	}
	if cwd, err := os.Getwd(); err == nil {
		candidates = append(candidates,
			filepath.Join(cwd, "frontend", "dist", "index.html"),
			filepath.Join(cwd, "build", "index.html"),
		)
	}
	if dataHome := os.Getenv("XDG_DATA_HOME"); dataHome != "" {
		candidates = append(candidates, filepath.Join(dataHome, "zare", "index.html"))
	} else if home, err := os.UserHomeDir(); err == nil {
		candidates = append(candidates, filepath.Join(home, ".local", "share", "zare", "index.html"))
	}
	candidates = append(candidates,
		"/usr/local/share/zare/index.html",
		"/usr/share/zare/index.html",
	)

	for _, candidate := range candidates {
		info, err := os.Stat(candidate)
		if err != nil || info.IsDir() {
			continue
		}
		abs, err := filepath.Abs(candidate)
		if err != nil {
			continue
		}
		u := url.URL{Scheme: "file", Path: abs}
		return u.String(), nil
	}
	return "", errors.New("frontend index.html not found; run 'make build' or install Zare with 'make install'")
}
