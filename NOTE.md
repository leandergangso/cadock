# Internal Notes

#### Caddy full support?

Instead of mapping caddy config in deploy.yaml to JSON request to admin-API, let us
just define the raw JSON route endpoint that we want to have had happen?

E.g

```yaml
servers:
  app:
    host: my-server

services:
  myapi:
    image: namespace/image:latest
    servers:
      - app
    caddy: # mapping YAML directly to JSON - @id and match is auto created if not specified directly?
      routes: # unsure if i want to support multiple routes or not?
        - handle:
            - handler: reverse_proxy
              health_checks: # have good defaults to that all vaules dont need to be specified and can be ignored
                active:
                  expect_status: 200
                  interval: 1s
                  method: GET
                  timeout: 5s
                  uri: /up
              upstreams:
                - dial: 127.0.0.1:32769 # need a good way to still handle this correctly given dynamic port mapping that cadock needs to manage!
```
