package main

import (
	"log"
	"os"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/sh4869221b/azerlay/scripts/mygo-probe/internal/bench"
	"github.com/sh4869221b/azerlay/scripts/mygo-probe/internal/layer"
	"github.com/sh4869221b/azerlay/scripts/mygo-probe/internal/sample"
)

func main() {
	// Small overlay updates can use MyGo's software damage renderer without a Vulkan client.
	if _, set := os.LookupEnv("MYGO_GPU"); !set {
		if err := os.Setenv("MYGO_GPU", "0"); err != nil {
			log.Fatal(err)
		}
	}
	options, err := sample.ReadOptions()
	if err != nil {
		log.Fatal(err)
	}
	runner, err := bench.New()
	if err != nil {
		log.Fatal(err)
	}
	mygo.App.SetName("azerlay-mygo-probe")
	mygo.App.WhenReady(func() {
		if err := layer.Supported(); err != nil {
			log.Fatal(err)
		}
		w := mygo.NewWindow(mygo.WindowOptions{
			Title:             "Azerlay synthetic probe",
			Width:             options.Width,
			Height:            options.Height,
			Hidden:            true,
			Frameless:         true,
			AlwaysOnTop:       true,
			SkipTaskbar:       true,
			DisableFocus:      true,
			IgnoreMouseEvents: true,
			Transparent:       true,
			DisableShadow:     true,
			Content:           ui.View(func() { view(options, runner.Painted) }),
		})
		if err := layer.Check(w); err != nil {
			log.Fatal(err)
		}
		w.SetOpacity(.88)
		w.ShowInactive()
		go func() {
			if err := runner.Run(mygo.RunOnMain, update, mygo.App.Quit); err != nil {
				log.Fatal(err)
			}
		}()
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}
