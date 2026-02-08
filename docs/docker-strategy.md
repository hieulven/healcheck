# Docker Strategy - healcheck

## Approach: Multi-Stage Build

Two stages — a fat build stage and a minimal runtime stage.

## Dockerfile

```dockerfile
# ── Stage 1: Build ──────────────────────────────
FROM golang:1.25-alpine AS build

WORKDIR /src
COPY go.mod ./
# COPY go.sum ./ (uncomment if external deps are added)
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /healcheck .

# ── Stage 2: Runtime ────────────────────────────
FROM scratch

COPY --from=build /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
COPY --from=build /healcheck /healcheck

ENTRYPOINT ["/healcheck"]
```

## Key Decisions

### Why `scratch` base?

- The Go binary is fully static (`CGO_ENABLED=0`)
- No shell, no package manager — smallest possible attack surface
- Final image will be ~5-8 MB

### Why copy CA certificates?

- `scratch` has no root CA bundle
- HTTPS requests will fail TLS verification without it
- We copy the bundle from the Alpine build stage

### Build flags

| Flag | Purpose |
|---|---|
| `CGO_ENABLED=0` | Static binary, no libc dependency |
| `GOOS=linux` | Target Linux (container runtime) |
| `-ldflags="-s -w"` | Strip debug info, reduce binary size |

## Usage

### Build

```bash
docker build -t healcheck .
```

### Run with file (bind mount)

```bash
docker run --rm -v $(pwd)/testdata:/data healcheck /data/urls.txt
```

### Run with stdin pipe

```bash
cat urls.txt | docker run --rm -i healcheck
```

### Run with flags

```bash
docker run --rm -i healcheck --concurrency=20 --timeout=5 --retries=2 < urls.txt
```

## Image Size Estimate

| Stage | Size |
|---|---|
| Build (`golang:1.25-alpine`) | ~250 MB (discarded) |
| Runtime (`scratch` + binary + certs) | ~5-8 MB |

## Network Considerations

- Container needs outbound internet access to check URLs
- Default Docker networking (bridge) is sufficient
- No ports need to be exposed (CLI tool, not a server)

## Future Enhancements (out of scope for POC)

- Add `--version` injection via `-ldflags "-X main.version=..."` at build time
- GitHub Actions workflow to build and push to a registry
- Add a `HEALTHCHECK` instruction if this ever becomes a long-running service
