// Package layer checks GTK's layer-shell state from MyGo's main thread.
package layer

import (
	"errors"
	"fmt"

	"github.com/ebitengine/purego"
	"github.com/egoist/mygo"
)

var (
	ErrUnavailable = errors.New("ERR_LAYER_SHELL_UNAVAILABLE")
	handle         uintptr
)

// Open obtains a handle to the GTK4 layer-shell library for the lifetime of
// the probe. MyGo loads it before GTK initialization.
func Open() (uintptr, error) {
	if handle != 0 {
		return handle, nil
	}
	h, err := purego.Dlopen("libgtk4-layer-shell.so.0", purego.RTLD_NOW|purego.RTLD_LOCAL)
	if err != nil {
		return 0, fmt.Errorf("%w: %v", ErrUnavailable, err)
	}
	handle = h
	return h, nil
}

func bind(target any, name string) error {
	h, err := Open()
	if err != nil {
		return err
	}
	symbol, err := purego.Dlsym(h, name)
	if err != nil {
		return fmt.Errorf("%w: %v", ErrUnavailable, err)
	}
	purego.RegisterFunc(target, symbol)
	return nil
}

// Supported must run after MyGo is ready and before window creation.
func Supported() error {
	var supported func() int32
	if err := bind(&supported, "gtk_layer_is_supported"); err != nil {
		return err
	}
	if supported() == 0 {
		return ErrUnavailable
	}
	return nil
}

// Check verifies the window is a layer surface before it can be shown.
func Check(w *mygo.Window) error {
	if w.IsVisible() {
		return fmt.Errorf("%w: expected hidden window", ErrUnavailable)
	}
	var isLayer func(uintptr) int32
	if err := bind(&isLayer, "gtk_layer_is_layer_window"); err != nil {
		return err
	}
	h := w.NativeHandle()
	if h == 0 || isLayer(h) == 0 {
		return fmt.Errorf("%w: window is not a layer surface", ErrUnavailable)
	}
	return nil
}
