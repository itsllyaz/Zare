// Package api implements the small JSON bridge used by the React frontend.
// The GUI passes JSON messages to Service.Handle and writes the JSON result
// back into the webview.
package api

import (
	"encoding/json"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/yafetgetachew/zare/internal/application"
	"github.com/yafetgetachew/zare/internal/calendar"
	"github.com/yafetgetachew/zare/internal/clipboard"
	"github.com/yafetgetachew/zare/internal/config"
	"github.com/yafetgetachew/zare/internal/formatter"
)

// GregorianInfo is the Gregorian date shown next to the Ethiopian date.
type GregorianInfo struct {
	Year    int `json:"year"`
	Month   int `json:"month"`
	Day     int `json:"day"`
	Weekday int `json:"weekday"`
}

// TodayInfo is the payload returned for the current date.
type TodayInfo struct {
	Ethiopian          calendar.Date `json:"ethiopian"`
	Gregorian          GregorianInfo `json:"gregorian"`
	Formatted          string        `json:"formatted"`
	GregorianFormatted string        `json:"gregorian_formatted"`
	WeekdayEN          string        `json:"weekday_en"`
	WeekdayAM          string        `json:"weekday_am"`
	MonthEN            string        `json:"month_en"`
	MonthAM            string        `json:"month_am"`
	ISO                string        `json:"iso"`
}

// Bootstrap is the initial payload for the frontend.
type Bootstrap struct {
	Settings config.Config  `json:"settings"`
	Today    TodayInfo      `json:"today"`
	Month    calendar.Month `json:"month"`
}

// SaveSettingsResult is returned after preferences are persisted.
type SaveSettingsResult struct {
	Settings config.Config `json:"settings"`
	Today    TodayInfo     `json:"today"`
}

// Service holds the current configuration and exposes the bridge methods.
type Service struct {
	mu   sync.Mutex
	cfg  config.Config
	app  *application.App
	Now  func() time.Time
	Save func(config.Config) error
	Copy func(string) error
}

// New creates a Service. Tests can replace Now, Save and Copy.
func New(cfg config.Config) *Service {
	s := &Service{
		cfg:  cfg.Normalized(),
		Now:  time.Now,
		Save: config.Save,
		Copy: clipboard.Copy,
	}
	s.resetAppLocked()
	return s
}

func (s *Service) now() time.Time {
	if s.Now != nil {
		return s.Now()
	}
	return time.Now()
}

func (s *Service) resetAppLocked() {
	s.app = application.New(s.cfg)
	s.app.Now = s.now
}

// Settings returns the current configuration.
func (s *Service) Settings() config.Config {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.cfg
}

// Bootstrap returns settings, today's date and the current month.
func (s *Service) Bootstrap() Bootstrap {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.bootstrapLocked()
}

func (s *Service) bootstrapLocked() Bootstrap {
	today := s.todayInfoLocked()
	month, _ := calendar.BuildMonth(today.Ethiopian.Year, today.Ethiopian.Month, today.Ethiopian)
	return Bootstrap{Settings: s.cfg, Today: today, Month: month}
}

// Date returns today's date information.
func (s *Service) Date() TodayInfo {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.todayInfoLocked()
}

func (s *Service) todayInfoLocked() TodayInfo {
	d, g := s.app.Today()
	o := s.app.Options()
	return TodayInfo{
		Ethiopian: d,
		Gregorian: GregorianInfo{
			Year:    g.Year(),
			Month:   int(g.Month()),
			Day:     g.Day(),
			Weekday: int(g.Weekday()),
		},
		Formatted:          formatter.FormatDate(d, g, o),
		GregorianFormatted: formatter.FormatGregorian(g, o),
		WeekdayEN:          calendar.WeekdayName(d.Weekday(), calendar.LangEnglish),
		WeekdayAM:          calendar.WeekdayName(d.Weekday(), calendar.LangAmharic),
		MonthEN:            calendar.MonthName(d.Month, calendar.LangEnglish),
		MonthAM:            calendar.MonthName(d.Month, calendar.LangAmharic),
		ISO:                g.Format("2006-01-02"),
	}
}

// Month returns a month view. A zero year/month means today's month.
func (s *Service) Month(year, month int) (calendar.Month, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	today, _ := s.app.Today()
	if year == 0 || month == 0 {
		year, month = today.Year, today.Month
	}
	return calendar.BuildMonth(year, month, today)
}

type monthParams struct {
	Year  int `json:"year"`
	Month int `json:"month"`
}

type copyParams struct {
	Text string `json:"text"`
}

type okResult struct {
	OK bool `json:"ok"`
}

// Handle dispatches one bridge request. The returned value is marshalled as
// JSON by the GUI layer.
func (s *Service) Handle(method string, params json.RawMessage) (any, error) {
	switch method {
	case "ping":
		return okResult{OK: true}, nil
	case "bootstrap":
		return s.Bootstrap(), nil
	case "date":
		return s.Date(), nil
	case "settings":
		return s.Settings(), nil
	case "month":
		var p monthParams
		if len(params) > 0 {
			if err := json.Unmarshal(params, &p); err != nil {
				return nil, fmt.Errorf("month: %w", err)
			}
		}
		return s.Month(p.Year, p.Month)
	case "save_settings":
		return s.saveSettings(params)
	case "copy":
		return s.copyText(params)
	default:
		return nil, fmt.Errorf("unknown method %q", method)
	}
}

func (s *Service) saveSettings(params json.RawMessage) (any, error) {
	var next config.Config
	if err := json.Unmarshal(params, &next); err != nil {
		return nil, fmt.Errorf("save_settings: %w", err)
	}
	next = next.Normalized()

	s.mu.Lock()
	defer s.mu.Unlock()
	if s.Save != nil {
		if err := s.Save(next); err != nil {
			return nil, err
		}
	}
	s.cfg = next
	s.resetAppLocked()
	return SaveSettingsResult{Settings: s.cfg, Today: s.todayInfoLocked()}, nil
}

func (s *Service) copyText(params json.RawMessage) (any, error) {
	var p copyParams
	if len(params) > 0 {
		if err := json.Unmarshal(params, &p); err != nil {
			return nil, fmt.Errorf("copy: %w", err)
		}
	}
	if strings.TrimSpace(p.Text) == "" {
		p.Text = s.Date().Formatted
	}
	if s.Copy != nil {
		if err := s.Copy(p.Text); err != nil {
			return nil, err
		}
	}
	return okResult{OK: true}, nil
}
