# Project structure

cmd/cadock/main.go

internal/cmd/
  root.go
  deploy.go
  rollback.go
  bootstrap.go
  status.go
  logs.go
  accessory.go
  config.go
  doctor.go

internal/deploy/
  schema.go
  load.go
  validate.go
  normalize.go
  resolve.go
  jsonschema.go

internal/engine/
  engine.go
  deploy.go
  rollback.go
  bootstrap.go
  status.go
  logs.go
  accessory.go

internal/plan/
  plan.go
  step.go
  execution.go
  executor.go
  reporter.go
  result.go

internal/ui/
  reporter.go
  prompt.go
  table.go

internal/sshx/
  ssh.go
  result.go
  options.go

internal/remote/
  host.go
  runner.go
  factory.go

internal/docker/
  client.go
  container.go
  image.go
  network.go
  volume.go
  logs.go
  labels.go

internal/caddy/
  client.go
  route.go
  upstream.go
  ids.go

internal/secret/
  age.go
  dotenv.go
  resolve.go
  env.go
  redact.go

internal/git/
  git.go

internal/system/
  bootstrap.go
  docker.go
  caddy.go
  distro.go
