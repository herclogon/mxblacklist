# mxblacklist

Simple HTTP service that checks an IPv4 address against common DNSBL (DNS blacklist) providers and returns JSON with the lookup results.

## Requirements
- Go 1.24.4+

## Running locally
```bash
go run main.go
# or with custom port/blacklists
PORT=8080 BLACKLISTS="zen.spamhaus.org,bl.spamcop.net" go run main.go
```

## API
- `GET /check?ip=<ipv4>`
  - `200 OK` if the IP is **not** listed.
  - `302 Found` if the IP **is** listed.
  - Response body (JSON):
    ```json
    {
      "ip": "203.0.113.5",
      "listed": false,
      "results": [
        {"list": "zen.spamhaus.org", "listed": false},
        {"list": "bl.spamcop.net", "listed": true, "response": "127.0.0.2"}
      ]
    }
    ```

### Environment variables
- `PORT` — HTTP listen port (default: `8080`).
- `BLACKLISTS` — comma-separated list of DNSBL zones (default: built-in list).

## Docker
Build and run using the distroless image:
```bash
docker build -t mxblacklist .
docker run -p 8080:8080 mxblacklist
```

## Notes
- Only IPv4 addresses are accepted.
- DNS lookups are bounded by a 5s timeout per request.
