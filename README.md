# MikroTik gNMI Prometheus Exporter

A Prometheus exporter for MikroTik RouterOS devices using gNMI (gRPC Network Management Interface). Collects interface counters, CPU, memory, and uptime metrics.

## Features

- **gNMI-native** - Uses native gNMI subscription (no CLI scraping)
- **Streaming telemetry** - Real-time metric updates via gNMI SUBSCRIBE
- **Single binary** - No dependencies, easy deployment
- **Docker ready** - Multi-arch images on GHCR
- **Grafana dashboard** - Pre-built dashboard included

## Metrics Collected

| Metric | Type | Description |
|--------|------|-------------|
| `mikrotik_interface_receive_bytes_total` | Counter | Bytes received per interface |
| `mikrotik_interface_transmit_bytes_total` | Counter | Bytes transmitted per interface |
| `mikrotik_cpu_usage_percent` | Gauge | Current CPU usage percentage |
| `mikrotik_memory_usage_bytes` | Gauge | Current memory usage in bytes |
| `mikrotik_uptime_seconds` | Gauge | Device uptime in seconds |

## Quick Start

### Docker Compose (Recommended)

```bash
git clone https://github.com/<username>/mikrotik-gnmi-exporter
cd mikrotik-gnmi-exporter

# Configure
cp config.example.yaml config.yaml
# Edit config.yaml with your MikroTik details

# Start stack (exporter + Prometheus + Grafana)
docker-compose up -d

# Access:
# - Prometheus: http://localhost:9090
# - Grafana: http://localhost:3000 (admin/admin)
# - Exporter metrics: http://localhost:9443/metrics
```

### Binary

```bash
# Download from releases
wget https://github.com/<username>/mikrotik-gnmi-exporter/releases/download/v0.1.0/mikrotik-gnmi-exporter_linux_amd64.tar.gz
tar xzf mikrotik-gnmi-exporter_linux_amd64.tar.gz

# Run
./exporter -target=192.168.88.1 -user=admin -pass=yourpass -insecure
```

### From Source

```bash
go build -ldflags="-s -w" -o exporter ./cmd/exporter
./exporter -target=192.168.88.1 -user=admin -pass=yourpass -insecure
```

## Configuration

| Flag | Env Var | Config Key | Default | Description |
|------|---------|------------|---------|-------------|
| `-target` | `TARGET` | `target` | *required* | MikroTik IP/FQDN |
| `-user` | `USERNAME` | `username` | *required* | Username |
| `-pass` | `PASSWORD` | `password` | *required* | Password |
| `-port` | `PORT` | `port` | `57400` | gNMI port |
| `-insecure` | `INSECURE` | `insecure` | `true` | Skip TLS verify |
| `-interval` | `INTERVAL` | `interval` | `30s` | Scrape interval |
| `-listen` | `LISTEN_ADDR` | `listen_addr` | `:9443` | HTTP listen address |
| `-path` | `METRICS_PATH` | `metrics_path` | `/metrics` | Metrics endpoint path |

Config file (`config.yaml`):
```yaml
target: "192.168.88.1"
username: "admin"
password: "yourpassword"
port: 57400
insecure: true
interval: 30s
listen_addr: ":9443"
metrics_path: "/metrics"
```

## MikroTik Setup

Enable gNMI on RouterOS v7:

```routeros
/interface/gnmi/set enabled=yes port=57400 tls=yes
/user/add name=prometheus password=yourpass group=read
```

For self-signed certs (default), use `-insecure=true`.

## Architecture

```
┌─────────────┐     gNMI SUBSCRIBE      ┌──────────────┐
│  MikroTik   │◄────────────────────────│   Exporter   │
│  RouterOS   │   Streaming Updates     │  (Go/gNMI)   │
└─────────────┘                         └──────┬───────┘
                                               │
                                               ▼
                                        ┌──────────────┐
                                        │  Prometheus  │
                                        │  (scrape)    │
                                        └──────┬───────┘
                                               │
                                               ▼
                                        ┌──────────────┐
                                        │   Grafana    │
                                        │  (dashboard) │
                                        └──────────────┘
```

## Development

```bash
# Run tests
make test

# Lint
make lint

# Build
make build

# Docker build
make docker

# Run locally
make run TARGET=192.168.88.1 USER=admin PASS=yourpass
```

## Release

Tag a version to trigger GoReleaser:

```bash
git tag v0.1.0
git push origin v0.1.0
```

This builds:
- Multi-arch binaries (linux/darwin/windows, amd64/arm64)
- Docker images on GHCR
- Checksums & changelog

## License

MIT License - see LICENSE file.

## Contributing

1. Fork
2. Create feature branch
3. Add tests
4. Submit PR

---

**Note:** Requires MikroTik RouterOS v7 with gNMI support. Tested on CHR 7.x.