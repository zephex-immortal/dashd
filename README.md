# 📊 dashd

**Server dashboard. One Go binary. No dependencies.**

Drop it on any Linux machine, run it, open the browser. That's it.

```
scp dashd root@your-vps:~/
./dashd
# → http://localhost:9090
```

## Features

| Section | What you get |
|---------|-------------|
| **System** | hostname, kernel, architecture, uptime, boot time |
| **CPU** | model, cores/threads, per-core usage %, user/sys/iowait/steal breakdown, frequency, governor, cache L1-L3, load average, context switches, interrupts, forks |
| **Memory** | total/used/available, buffers, cached, swap, active/inactive, dirty, writeback, mapped, page tables, slab, hugepages, direct map |
| **Disks** | per-mount: size, usage %, inode %, filesystem, device model/serial |
| **IO** | per-device: reads/writes, bytes, I/O time, discards |
| **Network** | per-interface: MAC, MTU, speed, duplex, state, RX/TX bytes/packets/errors/drops, multicast |
| **TCP** | segments in/out, retransmission rate, active/passive opens, connection states |
| **UDP** | datagrams in/out, errors |
| **Connections** | by state: ESTABLISHED, TIME_WAIT, LISTEN, CLOSE_WAIT |
| **Processes** | top 50 by CPU: PID, RSS, VSZ, threads, FD count, nice, state |
| **Sockets** | listening ports (tcp/tcp6/udp), unix sockets |
| **Sensors** | CPU temperature |
| **Kernel** | loaded modules, entropy, open files |
| **Security** | SELinux, AppArmor status |

All of this from a single **6.5MB** binary. No Python, no Node, no agent, no open ports. Just `/proc` and `/sys`.

## Quick start

```bash
# Build (or download the release)
go build -o dashd .

# Run
./dashd

# Open in browser
open http://localhost:9090
```

The dashboard auto-refreshes every 5 seconds.

## Via Tailscale

```bash
./dashd
# Prints: 🔒  Tailscale: http://100.x.x.x:9090
```

No open firewall ports. No auth needed — Tailscale *is* the auth.

## Systemd

```bash
sudo tee /etc/systemd/system/dashd.service << EOF
[Unit]
Description=dashd - Server Dashboard
After=network.target

[Service]
ExecStart=/usr/local/bin/dashd 9090
Restart=always
RestartSec=5
User=root

[Install]
WantedBy=multi-user.target
EOF

sudo systemctl enable --now dashd
```

## API

```
GET /api/sysinfo  →  JSON with all metrics
GET /             →  HTML dashboard
```

## Why?

Because `htop` is terminal-only, `netdata` is overkill, and `cockpit` needs a whole service. This is just a binary.

## License

MIT
