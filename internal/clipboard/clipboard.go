// Package clipboard copies text using the standard Wayland/X11 clipboard
// utilities. It intentionally avoids a GUI toolkit dependency.
package clipboard

import (
	"errors"
	"os/exec"
	"strings"
)

// Copy writes text to the clipboard using wl-copy, xclip or xsel.
func Copy(text string) error {
	candidates := [][]string{
		{"wl-copy"},
		{"xclip", "-selection", "clipboard"},
		{"xsel", "--clipboard", "--input"},
	}
	for _, candidate := range candidates {
		path, err := exec.LookPath(candidate[0])
		if err != nil {
			continue
		}
		cmd := exec.Command(path, candidate[1:]...)
		cmd.Stdin = strings.NewReader(text)
		if err := cmd.Run(); err == nil {
			return nil
		}
	}
	return errors.New("no clipboard tool found; install wl-clipboard (Wayland) or xclip (X11)")
}
