# CLI structure

```text
cadock
├── init [--name <name>] [--force]
├── deploy [service] [--dirty]
├── rollback <service> [--server <name>]
├── status [service] [--server <name>] [--json]
├── logs <service> [--server <name>] [--tail <lines>] [-f|--follow]
├── start <service|--all> [--server <name>]
├── stop <service|--all> [--server <name>]
├── restart <service|--all> [--server <name>]
├── remove <service|--all> [--server <name>] [--volumes]
├── accessory
│   ├── status [name] [--server <name>] [--json]
│   ├── logs <name> [--server <name>] [--tail <lines>] [-f|--follow]
│   ├── start <name> [--server <name>]
│   ├── stop <name> [--server <name>]
│   ├── restart <name> [--server <name>]
│   └── remove <name> [--server <name>] [--volumes]
├── config
│   ├── validate
│   └── schema [--output <path>]
├── caddy
│   ├── status [--server <name>]
│   └── routes [--server <name>]
├── docker
│   ├── ps [--server <name>] [-a|--all]
│   └── images [--server <name>]
├── secret
├── recipient
├── server
└── version
```

Global:

```text
cadock [-c|--config <path>] [-v|--verbose] [--no-color] <command>
```
