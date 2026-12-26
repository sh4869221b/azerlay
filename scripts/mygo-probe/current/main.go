package main

import (
	"fmt"
	"log"
	"os"
	"runtime"

	"github.com/diamondburned/gotk4/pkg/glib/v2"
	"github.com/sh4869221b/azerlay/internal/config"
	"github.com/sh4869221b/azerlay/internal/overlay"
	"github.com/sh4869221b/azerlay/internal/renderer"
	"github.com/sh4869221b/azerlay/scripts/mygo-probe/internal/bench"
	"github.com/sh4869221b/azerlay/scripts/mygo-probe/internal/sample"
)

func main() {
	runtime.LockOSThread()
	options, err := sample.ReadOptions()
	if err != nil {
		log.Fatal(err)
	}
	runner, err := bench.New()
	if err != nil {
		log.Fatal(err)
	}
	o := config.Overlay{Anchor: "center", Scale: 1, Opacity: .88, Mode: options.Mode, ShowProfileName: true, ShowStatus: true, ShowUnbound: true}
	a := config.Appearance{Theme: options.Theme, FontScale: float64(options.FontScale), HighContrast: options.HighContrast}
	status := sampleStatus(options.Message)
	snapshots := []*renderer.OverlaySnapshot{sampleSnapshot(0, status), sampleSnapshot(1, status)}
	frame := renderer.Prepare(snapshots[0], renderer.NewOptions(o, a, true), float64(options.Width), float64(options.Height))
	fmt.Println(frame.NaturalSize())
	if os.Getenv("SIZE") != "" {
		return
	}
	w, err := overlay.New(o)
	if err != nil {
		log.Fatal(err)
	}
	defer w.Close()
	loop := glib.NewMainLoop(nil, false)
	w.SetDrawObserver(func(s *renderer.OverlaySnapshot) {
		if s != nil {
			runner.Painted()
		}
	})
	update := func(i int) { w.SetRenderContent(snapshots[i%2], o, a, true) }
	update(0)
	w.SetVisible(true)
	go func() {
		if err := runner.Run(func(fn func()) { glib.IdleAdd(fn) }, update, loop.Quit); err != nil {
			log.Fatal(err)
		}
	}()
	loop.Run()
}
