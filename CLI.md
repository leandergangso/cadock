# CLI structure

cadock
├── init [--name <name>] [--force] [-y|--yes]
├── bootstrap [--host <ssh-host>] [--group <server-group>] [--caddy <auto|true|false>] [-y|--yes]
├── deploy [service] [--tag <tag>] [--dirty] [--host <ssh-host>] [--group <server-group>] [--skip-healthcheck] [-y|--yes]
├── rollback [service] [--host <ssh-host>] [--group <server-group>] [-y|--yes]
├── status [service] [--host <ssh-host>] [--group <server-group>] [--json]
├── logs [service] [--host <ssh-host>] [--group <server-group>] [--tail <lines>] [-f|--follow] [--since <duration>]
├── start <service|--all> [--host <ssh-host>] [--group <server-group>] [-y|--yes]
├── stop <service|--all> [--host <ssh-host>] [--group <server-group>] [-y|--yes]
├── restart <service|--all> [--host <ssh-host>] [--group <server-group>] [-y|--yes]
├── remove <service|--all> [--host <ssh-host>] [--group <server-group>] [--volumes] [-y|--yes]
├── ? build [service] [--tag <tag>] [--no-cache] [--platform <platform>]
├── ? push [service] [--tag <tag>]
├── accessory
│   ├── logs <name> [--host <ssh-host>] [--group <server-group>] [--tail <lines>] [-f|--follow] [--since <duration>]
│   ├── start <name> [--host <ssh-host>] [--group <server-group>] [-y|--yes]
│   ├── stop <name> [--host <ssh-host>] [--group <server-group>] [-y|--yes]
│   ├── restart <name> [--host <ssh-host>] [--group <server-group>] [-y|--yes]
│   ├── status [name] [--host <ssh-host>] [--group <server-group>] [--json]
│   └── remove <name> [--host <ssh-host>] [--group <server-group>] [--volumes] [-y|--yes]
├── config
│   ├── ? render [--service <name>] [--redact] [--json]
│   ├── validate [--strict]
│   └── schema [--output <path>]
├── caddy
│   ├── status [--host <ssh-host>] [--group <server-group>] [--json]
│   ├── routes [--host <ssh-host>] [--group <server-group>] [--json]
│   ├── reload [--host <ssh-host>] [--group <server-group>] [-y|--yes]
│   └── remove <service> [--host <ssh-host>] [--group <server-group>] [-y|--yes]
├── docker
│   ├── ps [--host <ssh-host>] [--group <server-group>] [-a|--all] [--json]
│   ├── images [--host <ssh-host>] [--group <server-group>] [--json]
│   └── cleanup [--host <ssh-host>] [--group <server-group>] [--containers] [--images] [--volumes] [-y|--yes]
└── ? doctor [--host <ssh-host>] [--group <server-group>] [--local] [--remote] [--json]

Global: cadock [-f|--file <path>] [-v|--verbose] [--no-color] <command>
