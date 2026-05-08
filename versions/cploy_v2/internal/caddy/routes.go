package caddy

// RoutePatch is the small unit cadock intends to mutate during blue/green deploys.
// It is deliberately low-level because Caddy JSON shape can evolve with features.
type UpstreamPatch struct {
	Dial string `json:"dial"`
}

func ServiceRouteID(project, target, service string) string {
	return "cadock:" + project + ":" + target + ":service:" + service
}

func UpstreamDial(host string, port int) string {
	return host + ":" + itoa(port)
}

func itoa(v int) string {
	if v == 0 {
		return "0"
	}
	var b [20]byte
	i := len(b)
	for v > 0 {
		i--
		b[i] = byte('0' + v%10)
		v /= 10
	}
	return string(b[i:])
}
