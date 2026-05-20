package caddy

func RouteID(project string, service string) string {
	return "cadock-" + project + "-" + service + "-route"
}
