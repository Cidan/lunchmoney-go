# syntax=docker/dockerfile:1.7

# --- build stage ------------------------------------------------------------
FROM golang:1.26.2-alpine AS build

WORKDIR /src

# Pull module cache first so source-only changes don't bust the download layer.
COPY go.mod go.sum ./
RUN go mod download

# Now copy the rest of the source.
COPY . .

# Build a fully static, stripped binary. The module is pure Go (no cgo), so
# the resulting binary runs on any minimal base image.
#
#   CGO_ENABLED=0     — pure-Go static binary
#   GOOS=linux        — pin target OS (defaults to the build host's)
#   -trimpath         — strip local filesystem paths from the binary
#   -ldflags="-s -w"  — strip symbol table + DWARF debug info
#   -buildvcs=false   — don't embed VCS info (no .git in the build context)
#
# To add another binary alongside lunchmoney-mcp, append another
# `go build ... -o /out/<name> ./cmd/<name>` invocation below and add
# a matching COPY in the final stage.
RUN CGO_ENABLED=0 GOOS=linux \
    go build -trimpath -ldflags="-s -w" -buildvcs=false \
    -o /out/lunchmoney-mcp \
    ./cmd/lunchmoney-mcp

# --- final stage ------------------------------------------------------------
# distroless/static: ~2 MB base, no shell, no package manager, runs as
# nonroot. CA certs are present, so the server can talk to the Lunch Money
# HTTPS API out of the box. Pair with a static Go binary and there's nothing
# to attack on the OS side.
FROM gcr.io/distroless/static-debian12:nonroot

COPY --from=build /out/lunchmoney-mcp /usr/local/bin/lunchmoney-mcp

# Server defaults to :8080 in --transport http mode.
EXPOSE 8080

USER nonroot:nonroot

# stdio is the default transport (for desktop MCP clients).
# For HTTP mode:
#   docker run --rm -p 8080:8080 lunchmoney-mcp \
#     --transport http --token "$LUNCHMONEY_TOKEN"
ENTRYPOINT ["/usr/local/bin/lunchmoney-mcp"]
