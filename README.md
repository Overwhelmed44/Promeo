# Promeo
**Automatic Prometheus service discovery with self-registration**

Promeo lets servers register themselves as Prometheus scrape targets. No manual config updates. No Prometheus restarts. Servers come and go, and Promeo keeps everything in sync automatically via HTTP Service Discovery. The default image bundles Prometheus, so you can get started without writing a single Prometheus configuration file
<br></br>

## ❔ The problem
Prometheus works great until infrastructure becomes dynamic. Every new server, VM, or container eventually requires updating scrape configurations\
Promeo eliminates that manual work. Servers simply register themselves, and Prometheus discovers them automatically using native HTTP Service Discovery
<br></br>

## ✨ Features

- Native Prometheus HTTP Service Discovery
- Self-registration via HTTP API
- Automatic expiration of inactive targets
- Multiple exporters per host
- JWT authentication
- Embedded Prometheus (optional)
- Zero Prometheus reloads
<br></br>

## 🎯 How It Works

1. **Servers register** themselves via a simple HTTP POST to Promeo
2. **Promeo stores** the targets and serves them at `/targets`
3. **Prometheus polls** `/targets` periodically using native HTTP SD
4. **Expired** targets are removed automatically
<br></br>

## 🚀 Quick Start

### Set this up on your metrics server:
### Docker compose

```yaml
services:
    promeo:
        image: ghcr.io/overwhelmed44/promeo:latest
        container_name: promeo
        ports:
            - 9009:9009
    grafana:
        ...
```
**Promeo is now ready to accept registrations!** You don't even need to worry about Prometheus configs - it is already running!
<br></br>

### Set this up on every server initialization:
### Server data
```json
{
  "labels": {
    "datacenter": "London",
    "service": "DB-Cluster"
  }
}
```
### Cron job
```sh
0 * * * * curl -s -X POST http://promeo:9009/register -H "Content-Type: application/json" -d @data.json
```
**Done!** Prometheus will start scraping your server within a minute!
<br></br>

## 🧠 Advanced usage
### Full registration body
```json
{
  "addr": {
    "host": "1.2.3.4",
    "ports": [9100, 9115]
  },
  "labels": {
    "datacenter": "London",
    "service": "DB-Cluster"
  }
}
```
`addr` is optional. If omitted, Promeo uses the client's IP address and 9100 port\
`host` is optional. If omitted, Promeo uses the client's IP address\
`ports` lets you register multiple exporters running on the same machine
<br></br>

### Custom Prometheus configuration
```yaml
services:
    promeo:
        image: ghcr.io/overwhelmed44/promeo:latest
        container_name: promeo
        ports:
            - 9009:9009
        volume:
            ./your_conf.yml:/etc/prometheus/prometheus.yml
    grafana:
        ...
```
Don't forget to discover services via Promeo
```yml
scrape_configs:
  - job_name: dynamic
    http_sd_configs:
      - url: http://localhost:9009/targets
        refresh_interval: 60s
```
<br></br>

### Running Prometheus and Promeo separately
```yaml
services:
    promeo:
        image: ghcr.io/overwhelmed44/promeo:latest-standalone
        container_name: promeo
        ports:
            - 9009:9009
    prometheus:
        ...
    grafana:
        ...
```
Configure Prometheus to use Promeo as an HTTP SD endpoint:
```yml
scrape_configs:
  - job_name: dynamic
    http_sd_configs:
      - url: http://promeo:9009/targets
        refresh_interval: 60s
        authorization:  # If SECRET_KEY is set
            type: Bearer
            credentials: 'your-jwt-token'
```
<br></br>

## ⚙️ Configuration
Promeo is configured entirely through environment variables:
| Variable | Default | Description |
|----------|---------|-------------|
| HOST | `0.0.0.0` | Listening address |
| PORT | `9009` | Listening port |
| SECRET_KEY | none | Secret used to sign JWT tokens |
| EXPIRES_AFTER | `86400` | Registration lifetime in seconds |
| RETENTION_SIZE | `0` | Prometheus `retention.size` |
| RETENTION_TIME | `15d` | Prometheus `retention.time` |