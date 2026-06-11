# server-stats-agent

A lightweight Go agent that exposes server metrics as a JSON HTTP endpoint,
designed to power dynacat `custom-api` widgets.

## Project structure

```
server-stats-agent/
├── main.go          # flags, HTTP server, wires collectors together
├── response.go      # all JSON structs
├── go.mod
├── Dockerfile
└── collector/
    ├── cpu.go       # CPU % + per-core + load average
    ├── memory.go    # RAM total/used/free/pct
    ├── disk.go      # disk usage per configured mountpoint
    ├── network.go   # live bytes/sec (two-sample)
    ├── uptime.go    # uptime seconds + formatted string
    └── docker.go    # container count + per-container CPU/RAM
```

## JSON response shape

```json
{
  "server_name": "Docker Server",
  "collected_at": "2025-01-01T12:00:00Z",
  "cpu": {
    "total_pct": 12.4,
    "per_core": [10.1, 14.7],
    "load_avg_1": 0.45,
    "load_avg_5": 0.32,
    "load_avg_15": 0.28
  },
  "memory": {
    "total": 17179869184,
    "used": 8589934592,
    "free": 8589934592,
    "used_pct": 50.0
  },
  "disks": [
    {
      "mountpoint": "/mnt_root",
      "name": "Root",
      "total": 107374182400,
      "used": 21474836480,
      "free": 85899345920,
      "used_pct": 20.0
    }
  ],
  "network": [
    {
      "interface": "eth0",
      "sent_per_sec": 102400,
      "recv_per_sec": 512000
    }
  ],
  "uptime": {
    "seconds": 432000,
    "format": "5d 0h 0m"
  },
  "docker": {
    "running": 3,
    "containers": [
      {
        "id": "abc123def456",
        "name": "glance",
        "image": "panonim/dynacat:latest",
        "status": "running",
        "cpu_pct": 0.4,
        "mem_used": 52428800,
        "mem_limit": 17179869184,
        "mem_pct": 0.3
      }
    ]
  }
}
```

Disabled collectors are omitted from the response entirely.

## Configuration

### Environment variables

| Variable      | Description                                 | Example                              |
|---------------|---------------------------------------------|--------------------------------------|
| `MOUNTPOINTS` | Comma-separated list of `path:Display Name` | `/mnt_root:Root,/mnt_data:Data Disk` |

### Flags

| Flag               | Default  | Description                           |
|--------------------|----------|---------------------------------------|
| `-port`            | `27973`  | Port to listen on                     |
| `-token`           | *(none)* | Bearer token — leave empty to disable |
| `-name`            | hostname | Server display name                   |
| `-collect-cpu`     | `true`   | Enable CPU collector                  |
| `-collect-memory`  | `true`   | Enable memory collector               |
| `-collect-disk`    | `true`   | Enable disk collector                 |
| `-collect-network` | `true`   | Enable network collector              |
| `-collect-uptime`  | `true`   | Enable uptime collector               |
| `-collect-docker`  | `true`   | Enable Docker collector               |

### .env file (local development only)

The agent loads a `.env` file if present, but only for keys not already set in
the environment. In production Docker injects vars directly so the file is ignored.

```env
MOUNTPOINTS=/mnt_root:Root,/mnt_server:Server,/mnt_data:Data Disk
```

## Build

```bash
go mod tidy
go build -o server-stats-agent .
```

## Run locally

```bash
# With a .env file present
./server-stats-agent -name "Docker Server" -port 27973 -token "your_secret_token"

# Or inline
MOUNTPOINTS="/:Root" ./server-stats-agent -name "Docker Server"

# Disable a collector
./server-stats-agent -collect-docker=false
```

## Docker Compose (Docker Server)

```yaml
services:
  server-stats-agent:
    build: ./server-stats-agent
    container_name: server-stats-agent
    restart: unless-stopped
    network_mode: host
    pid: host
    environment:
      MOUNTPOINTS: "/mnt_root:Root,/mnt_server:Server,/mnt_data:Data Disk"
    command:
      - "-name=Docker Server"
      - "-port=27973"
      - "-token=your_secret_token"
      - "-collect-uptime=false"
    volumes:
      - /:/mnt_root:ro
      - /srv:/mnt_server:ro
      - /data:/mnt_data:ro
      - /var/run/docker.sock:/var/run/docker.sock:ro
```

`network_mode: host` and `pid: host` are required so gopsutil reads host
metrics instead of the container's own.

## Game Server (no Docker)

Deploy the binary and run it as a systemd service:

```bash
scp server-stats-agent user@192.168.1.167:/usr/local/bin/

cat > /etc/systemd/system/server-stats-agent.service << EOF
[Unit]
Description=Server Stats Agent
After=network.target

[Service]
ExecStart=/usr/local/bin/server-stats-agent \
  -name="Game Server" \
  -port=27973 \
  -token=your_secret_token \
  -collect-docker=false
Environment=MOUNTPOINTS="/storage:Storage,/data:Data Disk"
Restart=always
RestartSec=5

[Install]
WantedBy=multi-user.target
EOF

systemctl daemon-reload
systemctl enable --now server-stats-agent
```

## Dynacat widget

```yaml
- type: custom-api
  title: Docker Server
  url: http://localhost:27973/api/stats
  headers:
    Authorization: Bearer your_secret_token
  cache: 10s
  template: |
    ...
```

## curl

```bash
curl http://localhost:27973/api/stats -H "Authorization: Bearer your_secret_token" | jq
```