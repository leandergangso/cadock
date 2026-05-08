package caddy

// RouteSpec describes one managed Caddy route.
type RouteSpec struct {
	RouteID       string
	ProxyID       string
	Domains       []string
	Upstreams     []string
	Headers       map[string]string
	HTTPSRedirect bool
}

func (s RouteSpec) route() map[string]any {
	handle := []map[string]any{}

	if len(s.Headers) > 0 {
		header := map[string]any{
			"handler": "headers",
			"response": map[string]any{
				"set": s.Headers,
			},
		}
		handle = append(handle, header)
	}

	upstreams := make([]map[string]string, 0, len(s.Upstreams))
	for _, upstream := range s.Upstreams {
		upstreams = append(upstreams, map[string]string{"dial": upstream})
	}

	proxy := map[string]any{
		"@id":       s.ProxyID,
		"handler":   "reverse_proxy",
		"upstreams": upstreams,
	}

	handle = append(handle, proxy)

	return map[string]any{
		"@id": s.RouteID,
		"match": []map[string]any{
			{"host": s.Domains},
		},
		"handle": handle,
	}
}
