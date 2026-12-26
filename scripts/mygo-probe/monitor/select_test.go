package main

import "testing"

func TestSelectMonitor(t *testing.T) {
	labels := []monitorLabel{
		{connector: "HEADLESS-1", description: "shared"},
		{connector: "HEADLESS-2", description: "HEADLESS-1"},
		{connector: "HEADLESS-3", description: "shared"},
	}
	for _, tc := range []struct {
		selector string
		index    int
		ok       bool
	}{
		{"", -1, true},
		{"HEADLESS-1", 0, true},
		{"HEADLESS-2", 1, true},
		{"shared", -1, false},
		{"absent", -1, false},
	} {
		t.Run(tc.selector, func(t *testing.T) {
			index, ok := selectMonitor(tc.selector, labels)
			if index != tc.index || ok != tc.ok {
				t.Fatalf("got (%d, %t), want (%d, %t)", index, ok, tc.index, tc.ok)
			}
		})
	}
	index, ok := selectMonitor("second", []monitorLabel{
		{connector: "HEADLESS-1", description: "first"},
		{connector: "HEADLESS-2", description: "second"},
	})
	if index != 1 || !ok {
		t.Fatalf("description lookup got (%d, %t)", index, ok)
	}
}
