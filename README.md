# tcp-lb

A **layer-4 TCP load balancer** in Go. Forwards raw TCP connections to upstream backends with **round-robin** or **least-connections** scheduling and periodic **health checks**.

Built to learn connection-level proxying without HTTP-aware middleware.

## Run

```bash
go build -o tcp-lb ./cmd/tcp-lb
# start two echo servers on 9001 and 9002, then:
./tcp-lb -listen :9000 -backends 127.0.0.1:9001,127.0.0.1:9002 -strategy least-conn
```

```bash
nc localhost 9000   # traffic is forwarded to a healthy backend
```

## Flags

| Flag | Default | Description |
|------|---------|-------------|
| `-listen` | `:9000` | Front-end listen address |
| `-backends` | `127.0.0.1:9001,127.0.0.1:9002` | Comma-separated upstreams |
| `-strategy` | `round-robin` | `round-robin` or `least-conn` |
| `-health-interval` | `3s` | TCP dial health probe interval |

## Layout

```
cmd/tcp-lb/           CLI
internal/lb/          Backend pool, health checker, TCP proxy
```

## Tests

```bash
go test ./...
```

## License

MIT — see [LICENSE](LICENSE).
