package docker

// Labels returns the standard Cadock Docker labels.
func Labels(project string, kind string, name string, slot string) map[string]string {
	labels := map[string]string{
		"cadock.managed": "true",
		"cadock.project": project,
		"cadock.kind":    kind,
		"cadock.name":    name,
	}

	if slot != "" {
		labels["cadock.slot"] = slot
	}

	return labels
}
