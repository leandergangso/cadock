# Deploy schema

```yaml
name: myapp

registry:
  server: ghcr.io
  username: leandergangso
  password: REGISTRY_PASSWORD

servers:
  web:
    hosts: [services]
    user: leander # optional
    port: 22 # optional

secrets:
  file: path/to/secrets.age
  recipients: path/to/recipients.txt

services:
  my-api:
    image: leandergangso/myimage
    build:
      context: .
      dockerfile: Dockerfile
    entrypoint: [something]
    command: [one, two]
    replicas: 3
    hosts: [web]
    port: 8080
    env_file: path/to/env
    env:
      PORT: "8080"
    secrets:
      - ADMIN
      - TOKEN
    volumes:
      - named_volume:/path/to/volume
      - /path/to/dir:/path/to/volume
    proxy:
      tls: true
      tls_redirect: true
      on_demand_tls:
        ask: endpoint
      forward_headers: true
      response_timeout: 10s
      domains: [api.domain.top]
    healthcheck:
      path: /healthz
      interval: 1
      timeout: 5

accessories:
  postgres:
    hosts: [web]
    image: postgres:18
    command: [something]
    ports:
      - 127.0.0.1:5432:5432
    volumes:
      - psql-db:/var/lib/postgresql/data
```

---

```yaml
name: myproject

registry:
  server: ghcr.io
  username: leander
  password: GHCR_TOKEN

secrets:
  file: .deploy/secrets.production.env.age
  identity: ~/.config/mydeploy/age.key

servers:
  web-1:
    host: 203.0.113.10
    user: deploy
    ssh_port: 22

  web-2:
    host: 203.0.113.11
    user: deploy # using default client ssh user by default ???
    ssh_port: 22

deploy:
  order: one_by_one
  timeout: 120s
  drain_timeout: 30s
  retain: 3
  rollback: true

services:
  web:
    image: ghcr.io/leander/myapp:latest
    servers: [web-1, web-2]
    port: 3000

    domains:
      - app.example.com
      - www.app.example.com

    env:
      APP_ENV: production
      LOG_LEVEL: info

    secrets:
      - DATABASE_URL
      - SECRET_KEY

    volumes:
      - /opt/myapp/storage:/app/storage

    healthcheck:
      path: /health
      interval: 2s
      timeout: 5s
      retries: 30

  worker:
    image: ghcr.io/leander/myapp:latest
    servers: [web-1]
    command: ./worker

    env:
      APP_ENV: production

    secrets:
      - DATABASE_URL
      - REDIS_URL
      - SECRET_KEY

accessories:
  postgres:
    image: postgres:16
    server: web-1
    port: 5432
    protected: true

    env:
      POSTGRES_USER: myapp
      POSTGRES_DB: myapp

    secrets:
      - POSTGRES_PASSWORD

    volumes:
      - /opt/myapp/postgres:/var/lib/postgresql/data

  redis:
    image: redis:7
    server: web-1
    port: 6379
    protected: true
    command: redis-server --appendonly yes

    volumes:
      - /opt/myapp/redis:/data
```

---

```yaml
name: myapp

registry:
  server: ghcr.io
  image: ghcr.io/leander/myapp
  username:
    env: REGISTRY_USERNAME
  password:
    secret: REGISTRY_PASSWORD

secrets:
  driver: age
  file: .deploy/secrets.production.env.age
  identity: ~/.config/mydeploy/age.key
  recipients:
    - age1example...

servers:
  web-1:
    host: 203.0.113.10
    user: deploy
    ssh_port: 22
    roles: [web]
    caddy_admin_api: http://localhost:2019
    docker_host: unix:///var/run/docker.sock
    workdir: /opt/myapp

  web-2:
    host: 203.0.113.11
    user: deploy
    ssh_port: 22
    roles: [web]
    caddy_admin_api: http://localhost:2019
    docker_host: unix:///var/run/docker.sock
    workdir: /opt/myapp

defaults:
  restart_policy: unless-stopped
  stop_timeout: 30s
  pull_policy: always

  labels:
    com.mydeploy.project: myapp
    com.mydeploy.managed: "true"

  env:
    clear:
      TZ: Europe/Oslo
    secret: []

  logging:
    driver: json-file
    options:
      max-size: 10m
      max-file: "5"

network:
  name: myapp
  driver: bridge
  external: false

deploy:
  strategy: blue_green
  order: one_by_one
  timeout: 120s
  drain_timeout: 30s
  min_ready_seconds: 5
  retain_containers: 3
  retain_images: 5
  rollback_on_failure: true
  verify_public_route: true

caddy:
  email: leander@example.com
  auto_https: true

  routes:
    app:
      domains:
        - app.example.com
        - www.app.example.com
      target: app
      port: 3000
      encode: zstd gzip

      headers:
        request:
          set:
            X-Forwarded-Proto: https
        response:
          set:
            Strict-Transport-Security: max-age=31536000; includeSubDomains; preload
            X-Content-Type-Options: nosniff
            X-Frame-Options: DENY
            Referrer-Policy: strict-origin-when-cross-origin

      redirects:
        - from: www.app.example.com
          to: app.example.com
          code: 308

app:
  image: ghcr.io/leander/myapp:latest
  roles: [web]
  replicas_per_server: 1
  port: 3000
  command: null
  args: []

  env:
    clear:
      RAILS_ENV: production
      LOG_LEVEL: info
    secret:
      - DATABASE_URL
      - SECRET_KEY_BASE

  files:
    - source: config/master.key
      target: /app/config/master.key
      mode: "0600"
      secret: RAILS_MASTER_KEY

  volumes:
    - source: /opt/myapp/storage
      target: /app/storage
      type: bind
      readonly: false

  healthcheck:
    type: http
    path: /up
    port: 3000
    interval: 2s
    timeout: 5s
    retries: 30
    start_period: 10s

  lifecycle:
    pre_deploy:
      - command: echo "starting deploy"
        run_on: local

    release:
      - command: bin/rails db:migrate
        run_on: first_web
        timeout: 120s

    post_deploy:
      - command: echo "deploy complete"
        run_on: local

workers:
  default:
    image:
      repository: ghcr.io/leander/myapp
      tag: latest

    roles: [web]
    replicas_per_server: 1
    command: bin/jobs

    env:
      clear:
        RAILS_ENV: production
        QUEUE: default
      secret:
        - DATABASE_URL
        - REDIS_URL
        - SECRET_KEY_BASE

    healthcheck:
      type: command
      command: pgrep -f "bin/jobs"
      interval: 10s
      timeout: 5s
      retries: 6

accessories:
  postgres:
    image:
      repository: postgres
      tag: "16"

    roles: [web]
    servers: [web-1]
    protected: true
    port: 5432
    expose: private

    env:
      clear:
        POSTGRES_USER: myapp
        POSTGRES_DB: myapp_production
      secret:
        - POSTGRES_PASSWORD

    volumes:
      - source: /opt/myapp/postgres
        target: /var/lib/postgresql/data
        type: bind
        readonly: false

    healthcheck:
      type: command
      command: pg_isready -U myapp
      interval: 5s
      timeout: 5s
      retries: 20

  redis:
    image:
      repository: redis
      tag: "7"

    roles: [web]
    servers: [web-1]
    protected: true
    port: 6379
    expose: private
    command: redis-server --appendonly yes

    volumes:
      - source: /opt/myapp/redis
        target: /data
        type: bind
        readonly: false

    healthcheck:
      type: command
      command: redis-cli ping
      interval: 5s
      timeout: 5s
      retries: 20
```
