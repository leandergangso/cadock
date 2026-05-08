package secret

// MergeEnv merges env maps in order. Later maps win.
func MergeEnv(items ...map[string]string) map[string]string {
	merged := map[string]string{}

	for _, item := range items {
		for key, value := range item {
			merged[key] = value
		}
	}

	return merged
}
