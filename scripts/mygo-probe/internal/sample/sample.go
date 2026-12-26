// Package sample provides the synthetic assignments and settings for both probes.
package sample

import (
	"fmt"
	"os"

	"github.com/sh4869221b/azerlay/internal/layout"
	"github.com/sh4869221b/azerlay/internal/profile"
)

const ProfileName = "Synthetic Cyborg II · 日本語"

type Assignment struct {
	Trigger        profile.TriggerKind
	Kind           profile.BindingKind
	Label          string
	BindingDisplay string
	Ambiguous      bool
}

// Assignments mirrors the synthetic fixture in internal/renderer/render_test.go.
func Assignments(index int, id string) []Assignment {
	if id == "stick.main" {
		return []Assignment{{Kind: profile.BindingStick, Label: "Stick", BindingDisplay: "Analog"}}
	}
	switch index % 7 {
	case 0:
		return []Assignment{{Trigger: profile.TriggerSingle, Kind: profile.BindingUnbound, Label: "Unbound"}}
	case 1:
		return []Assignment{{Trigger: profile.TriggerUnknown, Kind: profile.BindingUnknown, Label: "Unknown"}}
	case 2:
		return []Assignment{{Trigger: profile.TriggerSingle, Kind: profile.BindingKeyboard, Label: "日本語 action", BindingDisplay: "W"}}
	case 3:
		return []Assignment{
			{Trigger: profile.TriggerSingle, Kind: profile.BindingKeyboard, Label: "Primary action", BindingDisplay: "Q"},
			{Trigger: profile.TriggerLong, Kind: profile.BindingMacro, Label: "Hold macro", BindingDisplay: "Macro"},
			{Trigger: profile.TriggerDouble, Kind: profile.BindingKeyboard, Label: "Double action", BindingDisplay: "D"},
		}
	case 4:
		return []Assignment{{Trigger: profile.TriggerSingle, Kind: profile.BindingKeyboard, Label: "Duplicate", BindingDisplay: "E", Ambiguous: true}}
	case 5:
		return []Assignment{{Trigger: profile.TriggerSingle, Kind: profile.BindingKeyboard, Label: "長い日本語と English label é 👾 that must ellipsize", BindingDisplay: "R"}}
	default:
		return []Assignment{{Trigger: profile.TriggerSingle, Kind: profile.BindingMacro, Label: "Macro", BindingDisplay: "Macro"}}
	}
}

func Physical(index, step int, stick bool) (known, down bool) {
	if stick {
		return false, false
	}
	known, down = index%3 != 0, index%3 == 2
	if index == 2 {
		down = step%2 == 0
	}
	return
}

func Layout() layout.Definition {
	def, err := layout.LoadEmbedded("cyborg-ii", "left")
	if err != nil {
		panic(err)
	}
	return def
}

type Options struct {
	Mode, Theme, Message string
	HighContrast         bool
	FontScale            float32
	Width, Height        int
}

// The named image cases match TestRenderSamples. Benchmark mode uses the
// natural dimensions of its standard overlay.
func ReadOptions() (Options, error) {
	o := Options{Mode: "normal", Theme: "dark", FontScale: 1, Width: 710, Height: 710}
	switch name := os.Getenv("SAMPLE"); name {
	case "":
		o.Height = 684
	case "normal-dark":
	case "compact-light":
		o.Mode, o.Theme = "compact", "light"
	case "detailed-dark-hc":
		o.Mode, o.HighContrast = "detailed", true
	case "detailed-light-hc":
		o.Mode, o.Theme, o.HighContrast = "detailed", "light", true
	case "status-disconnected":
		o.Message = "Device disconnected"
	case "status-profile-missing":
		o.Message = "Profile missing"
	case "status-reload-failed":
		o.Mode, o.Message = "detailed", "Reload failed"
	case "font-large-narrow":
		o.Mode, o.Message, o.FontScale = "detailed", "Reload failed", 4
		o.Width, o.Height = 360, 400
	default:
		return Options{}, fmt.Errorf("unknown SAMPLE %q", name)
	}
	if mode := os.Getenv("MODE"); mode != "" {
		o.Mode = mode
	}
	if theme := os.Getenv("THEME"); theme != "" {
		o.Theme = theme
	}
	if message := os.Getenv("MESSAGE"); message != "" {
		o.Message = message
	}
	if hc := os.Getenv("HC"); hc != "" {
		if hc != "0" && hc != "1" {
			return Options{}, fmt.Errorf("HC must be 0 or 1")
		}
		o.HighContrast = hc == "1"
	}
	switch o.Mode {
	case "compact", "normal", "detailed":
	default:
		return Options{}, fmt.Errorf("unknown MODE %q", o.Mode)
	}
	switch o.Theme {
	case "light", "dark":
	default:
		return Options{}, fmt.Errorf("unknown THEME %q", o.Theme)
	}
	switch o.Message {
	case "", "Device disconnected", "Profile missing", "Reload failed":
	default:
		return Options{}, fmt.Errorf("unknown MESSAGE %q", o.Message)
	}
	return o, nil
}
