# ── Stage 1: Build React SPA ──
# Produces static assets in /src/dist that will be embedded into the Go
# binary at compile time via //go:embed in web/embed.go.
FROM node:22-alpine AS frontend
WORKDIR /src
COPY web/package.json web/package-lock.json ./
RUN npm install --no-audit --no-fund
COPY web/ ./
RUN npm run build

# ── Stage 2: Build Go binary with embedded frontend ──
# The frontend dist from stage 1 must be in web/dist before `go build`
# so the //go:embed all:dist directive can bake it into the binary.
FROM golang:1.25-alpine AS backend
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . ./
COPY --from=frontend /src/dist /src/web/dist
RUN CGO_ENABLED=0 go build -ldflags="-s -w" -o /parq .

# ── Stage 3: Runtime ──
# Only the binary is needed — all frontend assets are embedded.
# No external files, no web/dist mount, no -static-dir flag.
FROM alpine:3.21
RUN apk add --no-cache ca-certificates
COPY --from=backend /parq /parq
EXPOSE 8080
HEALTHCHECK --interval=30s --timeout=3s CMD wget -qO- http://localhost:8080/api/parquets || exit 1
ENTRYPOINT ["/parq", "-auto-discover"]
