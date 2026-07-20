# Docker Engine API Gateway

A deliberately unrestricted Go reverse proxy for the Docker Engine API. It forwards every Docker API endpoint, including streaming and connection-upgrade endpoints, to the local Docker Unix socket. The only application-level control is the `X-API-Key` header.

> Docker Engine access is effectively root-equivalent on the host. Treat this service as an administrative control plane, not a general public API.

## Run

```bash
cp .env.example .env
# replace API_KEY with a long, random value
docker compose up --build -d
```

The gateway listens on port `8080` and requires the Docker socket to be mounted.

```bash
curl -H "X-API-Key: $API_KEY" http://localhost:8080/version
curl -H "X-API-Key: $API_KEY" http://localhost:8080/containers/json
```

Docker CLI example:

```bash
export DOCKER_HOST=tcp://gateway.example.com:8080
export DOCKER_CUSTOM_HEADERS="X-API-Key: $API_KEY"
docker version
```

## Configuration

| Variable | Default | Purpose |
| --- | --- | --- |
| `API_KEY` | required | Exact value expected in `X-API-Key`. |
| `LISTEN_ADDR` | `:8080` | Address the gateway listens on. |
| `DOCKER_SOCKET` | `/var/run/docker.sock` | Docker Engine Unix socket to proxy. |

## Security posture

An IP allowlist plus a long random API key is a reasonable baseline only if the gateway is also behind HTTPS terminated by a trusted reverse proxy/load balancer. Without TLS, the key is sent in plaintext and can be replayed by anyone who captures it. The key grants complete Docker Engine access: creating privileged containers, mounting host paths, and escaping to host-level control are all possible.

For this deployment model, use all of the following:

- TLS at the edge, with HTTP-to-HTTPS redirect disabled for API clients if it risks header forwarding.
- Firewall/security-group IP allowlisting as described.
- A 32-byte-or-longer randomly generated key stored in a secret manager; rotate it on personnel or exposure events.
- Do not log request headers or expose this service through a CDN.

This project intentionally adds no endpoint, image, container, or command restrictions.

## Development

```bash
go test ./...
go build ./cmd/gateway
```
