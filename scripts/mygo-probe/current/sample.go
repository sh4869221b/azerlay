package main

import (
	"github.com/sh4869221b/azerlay/internal/renderer"
	"github.com/sh4869221b/azerlay/scripts/mygo-probe/internal/sample"
)

func sampleSnapshot(step int, status renderer.Status) *renderer.OverlaySnapshot {
	definition := sample.Layout()
	controls := make(map[string]renderer.Control, len(definition.Controls))
	for i, region := range definition.Controls {
		known, down := sample.Physical(i, step, region.ID == "stick.main")
		control := renderer.Control{Known: known, Down: down}
		for _, a := range sample.Assignments(i, region.ID) {
			control.Assignments = append(control.Assignments, renderer.Assignment(a))
		}
		controls[region.ID] = control
	}
	return renderer.NewSnapshot(definition, renderer.Content{ProfileName: sample.ProfileName, Controls: controls, Status: status})
}

func sampleStatus(message string) renderer.Status {
	switch message {
	case "Device disconnected":
		return renderer.StatusDisconnected
	case "Profile missing":
		return renderer.StatusProfileMissing
	case "Reload failed":
		return renderer.StatusReloadFailed
	default:
		return renderer.StatusNone
	}
}
