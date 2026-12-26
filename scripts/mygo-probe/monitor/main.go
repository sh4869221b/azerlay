package main

import (
	"fmt"
	"os"
	"time"

	"github.com/ebitengine/purego"
	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"

	"github.com/sh4869221b/azerlay/scripts/mygo-probe/internal/layer"
)

const (
	windowWidth  = 180
	windowHeight = 50
)

type monitorAPI struct {
	display                func() uintptr
	monitors               func(uintptr) uintptr
	count                  func(uintptr) uint32
	item                   func(uintptr, uint32) uintptr
	valid                  func(uintptr) int32
	connector, description func(uintptr) string
	set                    func(uintptr, uintptr)
	get                    func(uintptr) uintptr
	ref                    func(uintptr) uintptr
	unref                  func(uintptr)
	connect                func(uintptr, string, uintptr, uintptr, uintptr, uint32) uint64
	disconnect             func(uintptr, uint64)
}

func loadMonitorAPI() monitorAPI {
	h, err := layer.Open()
	if err != nil {
		panic(err) // Layer Shell is checked before creating the window.
	}
	var api monitorAPI
	purego.RegisterLibFunc(&api.display, h, "gdk_display_get_default")
	purego.RegisterLibFunc(&api.monitors, h, "gdk_display_get_monitors")
	purego.RegisterLibFunc(&api.count, h, "g_list_model_get_n_items")
	purego.RegisterLibFunc(&api.item, h, "g_list_model_get_item")
	purego.RegisterLibFunc(&api.valid, h, "gdk_monitor_is_valid")
	purego.RegisterLibFunc(&api.connector, h, "gdk_monitor_get_connector")
	purego.RegisterLibFunc(&api.description, h, "gdk_monitor_get_description")
	purego.RegisterLibFunc(&api.set, h, "gtk_layer_set_monitor")
	purego.RegisterLibFunc(&api.get, h, "gtk_layer_get_monitor")
	purego.RegisterLibFunc(&api.ref, h, "g_object_ref")
	purego.RegisterLibFunc(&api.unref, h, "g_object_unref")
	purego.RegisterLibFunc(&api.connect, h, "g_signal_connect_data")
	purego.RegisterLibFunc(&api.disconnect, h, "g_signal_handler_disconnect")
	return api
}

type watch struct {
	monitor uintptr
	id      uint64
}

func monitorProbe(w *mygo.Window, finish func(error)) {
	api := loadMonitorAPI()
	h := w.NativeHandle()
	target := os.Getenv("PROBE_OUTPUT")
	useDescription := os.Getenv("PROBE_DESCRIPTION") == "1"
	// Retain the selected connector or description across monitor removal.
	chooseTarget := target == ""
	var watches []watch
	clearWatches := func() {
		for _, v := range watches {
			api.disconnect(v.monitor, v.id)
			api.unref(v.monitor)
		}
		watches = nil
	}

	var apply func()
	// MyGo's display-list callback does not guarantee that the new monitor's
	// connector and description have both been populated yet.
	callback := purego.NewCallback(func(_, _, _ uintptr) { apply() })
	apply = func() {
		clearWatches()
		model := api.monitors(api.display())
		var labels []monitorLabel
		var monitors []uintptr
		for i := uint32(0); i < api.count(model); i++ {
			m := api.item(model, i)
			if m == 0 {
				continue
			}
			defer api.unref(m)
			for _, name := range []string{"notify::connector", "notify::description", "notify::valid"} {
				watches = append(watches, watch{api.ref(m), api.connect(m, name, callback, 0, 0, 0)})
			}
			if api.valid(m) != 0 {
				labels = append(labels, monitorLabel{api.connector(m), api.description(m)})
				monitors = append(monitors, m)
			}
		}
		fmt.Println("displays", len(monitors))
		if chooseTarget {
			for i := len(labels) - 1; i >= 0; i-- {
				if labels[i].connector != "" {
					target = labels[i].connector
					chooseTarget = false
					break
				}
			}
		}
		if useDescription {
			if i, ok := selectMonitor(target, labels); ok && i >= 0 && labels[i].connector == target && labels[i].description != "" {
				target = labels[i].description
				useDescription = false
				fmt.Println("using description")
			}
		}

		j, ok := selectMonitor(target, labels)
		if ok && j >= 0 && api.get(h) == monitors[j] && w.IsVisible() {
			fmt.Println("unchanged")
			return
		}
		w.Hide()

		// Exercise both lookup keys and the compositor-selected monitor
		// while the surface is hidden. Report results without identifiers.
		for i, label := range labels {
			for kind, key := range []string{label.connector, label.description} {
				k, unique := selectMonitor(key, labels)
				if key == "" || !unique {
					fmt.Println("unavailable or ambiguous", kind)
					continue
				}
				if k != i {
					continue // Connector names take precedence over descriptions.
				}
				api.set(h, monitors[k])
				fmt.Println("kind", kind, "matched", api.get(h) == monitors[i])
			}
		}
		api.set(h, 0)
		fmt.Println("compositor choice", api.get(h) == 0)
		if !ok || j < 0 {
			fmt.Println("hidden missing target")
			return
		}
		api.set(h, monitors[j])
		if api.get(h) != monitors[j] {
			finish(fmt.Errorf("monitor mismatch"))
			return
		}
		w.ShowInactive()
		fmt.Println("shown target", j)
	}
	apply()
	off := mygo.Screen.OnDisplaysChanged(apply)
	time.AfterFunc(4*time.Second, func() {
		mygo.RunOnMain(func() {
			off()
			clearWatches()
			finish(nil)
		})
	})
}

// positionProbe uses the public coordinate API, as in the original
// nine-position experiment. The compositor chooses the initial layer output.
func positionProbe(w *mygo.Window, finish func(error)) {
	bounds := mygo.Screen.PrimaryDisplay().Bounds
	w.ShowInactive()
	go func() {
		time.Sleep(300 * time.Millisecond)
		mygo.RunOnMain(w.Hide)
		time.Sleep(300 * time.Millisecond)
		mygo.RunOnMain(w.ShowInactive)
		for i := range 9 {
			x := bounds.X + 12 + (bounds.Width-windowWidth-24)*(i%3)/2
			y := bounds.Y + 16 + (bounds.Height-windowHeight-32)*(i/3)/2
			mygo.RunOnMain(func() {
				w.SetPosition(x, y)
				fmt.Println("position", i+1)
			})
			time.Sleep(450 * time.Millisecond)
		}
		mygo.RunOnMain(func() { finish(nil) })
	}()
}

func main() {
	var result error
	mygo.App.SetName("azerlay-monitor-probe")
	mygo.App.WhenReady(func() {
		finish := func(err error) {
			if err != nil {
				result = err
			}
			go mygo.App.Quit()
		}
		if err := layer.Supported(); err != nil {
			finish(err)
			return
		}
		w := mygo.NewWindow(mygo.WindowOptions{
			Title: "azerlay-monitor-probe", Width: windowWidth, Height: windowHeight,
			Frameless: true, AlwaysOnTop: true, SkipTaskbar: true,
			DisableFocus: true, IgnoreMouseEvents: true, Hidden: true, Transparent: true,
			Content: ui.View(func() { ui.Text("Azerlay monitor probe") }),
		})
		if err := layer.Check(w); err != nil {
			finish(err)
			return
		}
		if os.Getenv("PROBE_POSITIONS") == "1" {
			positionProbe(w, finish)
			return
		}
		monitorProbe(w, finish)
	})
	if err := mygo.App.Run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	if result != nil {
		fmt.Fprintln(os.Stderr, result)
		os.Exit(2)
	}
}
