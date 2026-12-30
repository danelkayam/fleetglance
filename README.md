# Fleetglance

Fleetglance is a lightweight terminal console for viewing live telemetry from a small fleet of self-hosted Linux machines.

It runs an agent on each monitored machine and a console on a Linux machine with an attached display.

![Fleetglance console](docs/assets/fleetglance-console.png)

## Status

Fleetglance is early-stage software. Expect breaking changes, incomplete documentation, and rough edges.

## Features

- Full-screen terminal fleet dashboard
- Agent-per-machine architecture
- Pull-based telemetry collection
- CPU, RAM, disk, uptime, and container status
- Simple YAML configuration
- Designed for a dedicated Linux display

## Reading the console

The ship header shows whether the agent's HTTP endpoint responded. The **STATUS** row shows whether the console retrieved telemetry. Both reflect the last completed poll.

| Header | STATUS | Meaning |
|---|---|---|
| PENDING | `--` | Waiting for the first poll to finish. |
| ONLINE | OK | Telemetry received. Individual metrics such as Docker containers can still be unavailable. |
| ONLINE | ERROR | The endpoint returned a non-200 status (including a redirect), invalid JSON, an error envelope, or no telemetry data. |
| ONLINE | TIMEOUT | The response started, but reading the body timed out. |
| OFFLINE | TIMEOUT | The request timed out before a response arrived, including during DNS lookup. |
| OFFLINE | DNS | The console could not resolve the hostname. |
| OFFLINE | ERROR | No HTTP response arrived for another reason, such as a refused connection. |

**OFFLINE** does not necessarily mean the machine is powered off. The top bar counts **healthy ships / configured ships**. Only `ONLINE` ships with `OK` count as healthy. For example, one ship returning HTTP 503 leaves the count at `7/8 SHIPS` when the other seven are healthy.

## Current limitations

- Supports up to 8 ships in the current console layout.
- Designed for local/self-hosted networks.
- No authentication or TLS handling is provided by Fleetglance itself.
- Custom themes and color palettes are not supported yet.
- Minimum supported terminal size is **80×24**. At this size, ship names or metric values may be shortened. The console keeps reachability and STATUS labels visible by hiding the status icon when space is tight.

## Architecture

Fleetglance has two components:

- `fleetglance-agent` runs on each monitored machine.
- `fleetglance-console` runs on the display machine.

The console polls each configured agent over HTTP and renders the fleet status.

![Fleetglance architecture](docs/assets/fleetglance-architecture.png)

## Configuration

Example `fleetglance.yaml`:

```yaml
version: 1

pull_interval: 5s
timeout: 2s

ships:
  donnager:
    url: http://donnager.example.local:9800
  nostromo:
    url: http://nostromo.example.local:9800
  rocinante:
    url: http://rocinante.example.local:9800
```

## Installation

See:

- [Installation](docs/installation.md)
- [Running on a Linux machine with an attached display](docs/linux-display.md)

## Development

Common development flow:

```sh
make format
make lint
make test
```

Local builds default to Linux AMD64. For 64-bit ARM Linux, use `make build GOARCH=arm64`.

```sh
make build
```

Build binaries for installation:

```sh
make build-release
```

The `dist/` directory contains Linux AMD64 and ARM64 binaries and their archives. Follow the [console installation instructions](docs/installation.md#console-installation) for your architecture.

### Local Agent development & running

Place `.env` in root dir like the following:

```sh
PORT=9800
DEBUG=true
LOG_FORMAT=console
```

And run:

```sh
go run cmd/agent/main.go
```

### Local Console development & running

> Run agent in localhost first or on a deployed remote.

Place fleetglance.yaml config like the following:

```yaml
version: 1

pull_interval: 5s
timeout: 2s

ships:
  valkyrie:
    url: http://localhost:9800

```

And run:

```sh
go run cmd/console/main.go -f ./fleetglance.yaml
```

## License

MIT
