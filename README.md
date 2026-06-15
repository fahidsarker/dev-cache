# dev-cache

A minimal in-memory HTTP cache for development. Use it to avoid hitting upstream APIs too often during local development — browsers, mobile apps, and backend services can talk to it directly over REST.

Data lives only in process memory and is lost on restart. This is intentional: dev-cache is for trusted dev environments, not production workloads.

## Install

Download the latest snapshot binary from [GitHub Releases](https://github.com/fahid/dev-cache/releases). Each push to `main` publishes cross-platform builds (`linux`, `darwin`, `windows` on `amd64` and `arm64`).

```bash
# Example: Linux amd64
curl -LO https://github.com/fahid/dev-cache/releases/latest/download/dev-cache_Linux_x86_64.tar.gz
tar xzf dev-cache_Linux_x86_64.tar.gz
./dev-cache
```

Or build from source:

```bash
go install github.com/fahid/dev-cache@latest
```

## Quick start

```bash
go run .
```

The server listens on `:8080` by default.

```bash
# Set a value (no TTL)
curl -X POST http://localhost:8080/users/123 \
  -d '{"name":"Ada"}' \
  -H 'Content-Type: application/json'

# Set with a 60-second TTL
curl -X POST 'http://localhost:8080/users/123?ttl=60' \
  -d '{"name":"Ada"}' \
  -H 'Content-Type: application/json'

# Get a value
curl http://localhost:8080/users/123

# Check if a key exists (no body)
curl -I http://localhost:8080/users/123

# Delete a key
curl -X DELETE http://localhost:8080/users/123
```

### Browser example

```javascript
// Set
await fetch('http://localhost:8080/api/data?ttl=300', {
  method: 'POST',
  headers: { 'Content-Type': 'application/json' },
  body: JSON.stringify({ cached: true }),
});

// Get
const res = await fetch('http://localhost:8080/api/data');
const data = await res.json();
```

## Docker

```bash
docker build -t dev-cache .
docker run -p 8080:8080 dev-cache
```

With auth:

```bash
docker run -p 8080:8080 -e DEVCACHE_TOKEN=dev-secret dev-cache
```

## API reference

Cache keys map to URL paths. A key like `users/123/profile` is accessed at `/users/123/profile`.

| Method   | Path       | Description                                      |
| -------- | ---------- | ------------------------------------------------ |
| `GET`    | `/*key`    | Return the stored value. `404` if missing/expired |
| `POST`   | `/*key`    | Store the request body. Optional `?ttl=<seconds>` |
| `PUT`    | `/*key`    | Same as `POST`                                   |
| `DELETE` | `/*key`    | Remove the key. Always returns `204`             |
| `HEAD`   | `/*key`    | `200` if the key exists, `404` otherwise         |
| `GET`    | `/_health` | Health check for reverse proxies                 |
| `GET`    | `/_stats`  | Key count and server uptime                      |

### Details

- **Body**: The raw request body is stored as-is. `Content-Type` is preserved and returned on `GET`.
- **TTL**: Pass `?ttl=300` on `POST`/`PUT` to expire after 300 seconds. Omit for no expiry.
- **Status codes**: `200` (get), `201` (set), `204` (delete), `404` (missing), `401` (unauthorized), `413` (body too large).

## Configuration

All settings are environment variables:

| Variable                 | Default                          | Description                    |
| ------------------------ | -------------------------------- | ------------------------------ |
| `DEVCACHE_ADDR`          | `:8080`                          | Listen address                 |
| `DEVCACHE_TOKEN`         | _(empty)_                        | Bearer token; empty disables auth |
| `DEVCACHE_CORS_ORIGINS`  | `*` (no auth) / `""` (with auth) | Comma-separated allowed origins |
| `DEVCACHE_MAX_BODY`      | `1048576` (1 MiB)                | Maximum POST/PUT body size     |
| `DEVCACHE_READ_TIMEOUT`  | `10s`                            | HTTP read timeout              |
| `DEVCACHE_WRITE_TIMEOUT` | `10s`                            | HTTP write timeout             |

### Example with auth and CORS

```bash
DEVCACHE_TOKEN=dev-secret \
DEVCACHE_CORS_ORIGINS=http://localhost:3000,http://localhost:5173 \
go run .
```

```bash
curl -H 'Authorization: Bearer dev-secret' http://localhost:8080/my-key
```

## Security

dev-cache is designed for **trusted development environments**. Security is optional and enabled via configuration.

- **Bearer token**: When `DEVCACHE_TOKEN` is set, all routes except `/_health` require `Authorization: Bearer <token>`.
- **CORS**: Configure `DEVCACHE_CORS_ORIGINS` to allow browser clients from specific origins. When auth is disabled, CORS defaults to `*`. When auth is enabled, you must set origins explicitly.
- **Browser warning**: If you embed the bearer token in client-side JavaScript, anyone with access to the page can read it. This is acceptable only in local dev or VPN-trusted setups. Prefer server-side callers when possible.
- **HTTPS**: The service binds plain HTTP. Put nginx, Caddy, or another reverse proxy in front for TLS termination.

## Reverse proxy

### nginx

```nginx
upstream devcache {
    server 127.0.0.1:8080;
}

server {
    listen 80;
    server_name cache.local;

    location / {
        proxy_pass http://devcache;
        proxy_set_header Host $host;
        proxy_set_header Authorization $http_authorization;
    }

    location /_health {
        proxy_pass http://devcache/_health;
        access_log off;
    }
}
```

If you mount dev-cache under a prefix (e.g. `/cache/`) **without** stripping the prefix, keys will include that prefix — `POST /cache/foo` stores key `cache/foo`.

### Caddy

```caddy
cache.local {
    reverse_proxy localhost:8080
}
```

Use `/_health` as the health check URI in your load balancer or orchestrator.

## dev-cache vs Redis

|                        | dev-cache                      | Redis                                       |
| ---------------------- | ------------------------------ | ------------------------------------------- |
| Protocol               | HTTP REST                      | Redis RESP (binary)                         |
| Client                 | Browser, curl, any HTTP client | redis-cli, language-specific Redis drivers  |
| Persistence            | None (in-memory only)          | Optional (RDB snapshots, AOF)               |
| Data structures        | String/blob only               | Strings, lists, sets, hashes, streams, etc. |
| TTL                    | Per-key via `?ttl=` query param | Native `EXPIRE` / `SETEX`                  |
| Clustering/replication | No                             | Yes                                         |
| Pub/sub                | No                             | Yes                                         |
| Transactions           | No                             | Yes (`MULTI`/`EXEC`)                        |
| Auth                   | Optional bearer token + CORS   | ACL, password                               |
| Typical use case       | Dev API response caching       | Production caching and data store           |

### When to use dev-cache

- You want a cache your **frontend can call directly** without a Redis client library.
- You are in a **trusted dev environment** and do not need persistence.
- You want something **trivial to run** (`go run .`) behind an existing reverse proxy.

### When to use Redis instead

- You need persistence, replication, or clustering.
- You need rich data structures (hashes, sorted sets, streams).
- You are running in production with proper ACLs and monitoring.

## Limitations

- No disk persistence — all data is lost on restart.
- No pub/sub, transactions, or atomic operations beyond single-key get/set/delete.
- Single process only — no clustering or replication.
- String/blob values only — no lists, sets, or hashes.
- Not suitable for storing production secrets or sensitive data.

## License

MIT
