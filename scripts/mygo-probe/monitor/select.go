package main

type monitorLabel struct {
	connector   string
	description string
}

func selectMonitor(selector string, labels []monitorLabel) (int, bool) {
	if selector == "" {
		return -1, true
	}
	connector, connectorCount := -1, 0
	for i, label := range labels {
		if label.connector == selector {
			connector, connectorCount = i, connectorCount+1
		}
	}
	if connectorCount != 0 {
		if connectorCount == 1 {
			return connector, true
		}
		return -1, false
	}
	description, descriptionCount := -1, 0
	for i, label := range labels {
		if label.description == selector {
			description, descriptionCount = i, descriptionCount+1
		}
	}
	if descriptionCount == 1 {
		return description, true
	}
	return -1, false
}
