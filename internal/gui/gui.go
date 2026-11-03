//go:build linux && cgo && !nogui

// Package gui implements the optional on-demand GTK 3 + WebKit2GTK 4.1 popup.
// It is deliberately small: one undecorated window, one web view, and a
// script-message bridge to the Go API.
package gui

/*
#cgo pkg-config: gtk+-3.0 webkit2gtk-4.1
#include <gtk/gtk.h>
#include <webkit2/webkit2.h>

int zare_run(const char *uri, int width, int height);
void zare_eval(const char *script);
void zare_close(void);
void zare_set_clipboard(const char *text);
*/
import "C"

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"runtime"
	"unsafe"
)

var messageHandler func(string)

// Run opens the GTK/WebKit window and blocks until it closes. handler is called
// on the GTK main thread for every JSON message from the frontend.
func Run(uri string, width, height int, handler func(string)) error {
	runtime.LockOSThread()
	gSetNames()
	messageHandler = handler
	defer func() { messageHandler = nil }()

	cURI := C.CString(uri)
	defer C.free(unsafe.Pointer(cURI))
	code := int(C.zare_run(cURI, C.int(width), C.int(height)))
	switch code {
	case 0:
		return nil
	case 1:
		return errors.New("cannot open a graphical display (is WAYLAND_DISPLAY or DISPLAY set?)")
	case 2:
		return errors.New("cannot create the WebKit view")
	default:
		return fmt.Errorf("GUI exited with code %d", code)
	}
}

// Eval evaluates JavaScript in the popup. It must be called on the GTK thread.
func Eval(script string) {
	cScript := C.CString(script)
	defer C.free(unsafe.Pointer(cScript))
	C.zare_eval(cScript)
}

// Close closes the popup.
func Close() {
	C.zare_close()
}

// SetClipboard writes text using GTK's clipboard. It is used as a fallback
// when wl-copy/xclip/xsel are unavailable.
func SetClipboard(text string) error {
	cText := C.CString(text)
	defer C.free(unsafe.Pointer(cText))
	C.zare_set_clipboard(cText)
	return nil
}

type rpcResponse struct {
	ID    int    `json:"id"`
	OK    bool   `json:"ok"`
	Data  any    `json:"data,omitempty"`
	Error string `json:"error,omitempty"`
}

// Respond resolves a pending JavaScript bridge promise.
func Respond(id int, data any, err error) {
	response := rpcResponse{ID: id, OK: err == nil, Data: data}
	if err != nil {
		response.Error = err.Error()
	}
	payload, marshalErr := json.Marshal(response)
	if marshalErr != nil {
		payload, _ = json.Marshal(rpcResponse{ID: id, Error: marshalErr.Error()})
	}
	Eval("window.__zareResolve&&window.__zareResolve(" + string(payload) + ");")
}

//export zareHandleMessage
func zareHandleMessage(message *C.char) {
	defer func() {
		if recovered := recover(); recovered != nil {
			fmt.Fprintf(os.Stderr, "zare: bridge panic: %v\n", recovered)
		}
	}()
	if messageHandler != nil {
		messageHandler(C.GoString(message))
	}
}

// gSetNames sets a stable program name so Wayland/Hyprland can match the
// window with a class rule.
func gSetNames() {
	cName := C.CString("zare")
	defer C.free(unsafe.Pointer(cName))
	C.g_set_prgname(cName)
	C.g_set_application_name(cName)
}
