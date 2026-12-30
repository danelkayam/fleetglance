# Installation

Fleetglance is currently pre-release and in rapid development.

This guide describes the basic installation flow.

## Agent installation via Docker

Run the agent on each monitored machine.

Docker Compose example:

```yaml
services:
  fleetglance-agent:
    image: danelkayam/fleetglance-agent:latest
    container_name: fleetglance-agent
    ports:
      - "9800:9800"
    volumes:
      - /var/run/docker.sock:/var/run/docker.sock:ro
    restart: unless-stopped
```

Verify that the agent is reachable:

```sh
curl http://localhost:9800/api/telemetry
```

## Console installation

On the display machine, run `uname -m` to check the architecture. Download the matching console archive or copy it from `dist/` after running `make build-release`. Run the commands for your architecture in the directory containing the archive.

### Linux AMD64 (`x86_64`)

```sh
tar -xzf fleetglance-console_linux_amd64.tar.gz
sudo install -m 0755 fleetglance-console_linux_amd64 /usr/local/bin/fleetglance-console
```

### Linux ARM64 (`aarch64`)

The ARM64 release requires a 64-bit OS. On a Raspberry Pi, use 64-bit Raspberry Pi OS.

```sh
tar -xzf fleetglance-console_linux_arm64.tar.gz
sudo install -m 0755 fleetglance-console_linux_arm64 /usr/local/bin/fleetglance-console
```

### Verify the installation

```sh
fleetglance-console --version
```

## Create configuration

Create the config directory:

```sh
mkdir -p ~/.config/fleetglance
```

Create the config file:

```sh
vim ~/.config/fleetglance/fleetglance.yaml
```

Example:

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

## Run the console

```sh
fleetglance-console -f ~/.config/fleetglance/fleetglance.yaml
```

## Verify from the console machine

From the machine running the console, verify that each agent is reachable:

```sh
curl http://donnager.example.local:9800/api/telemetry
```

If this does not work, the console will not be able to collect telemetry from that ship.
