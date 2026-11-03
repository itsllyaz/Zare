//go:build !linux || !cgo || nogui

package gui

import "errors"

// Run is unavailable in builds without GTK/WebKit support.
func Run(uri string, width, height int, handler func(string)) error {
	return errors.New("GUI support is not built; install gtk3 and webkit2gtk-4.1, then build without the nogui tag")
}

// Eval is a no-op in CLI-only builds.
func Eval(script string) {}

// Close is a no-op in CLI-only builds.
func Close() {}

// SetClipboard is unavailable in CLI-only builds.
func SetClipboard(text string) error {
	return errors.New("clipboard support is not built")
}

// Respond is a no-op in CLI-only builds.
func Respond(id int, data any, err error) {}
