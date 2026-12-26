# ── Stage 1: Build static portal via krew CLI ────────────────────────────────
FROM golang:1.27-alpine AS builder

WORKDIR /workspace
COPY go/ ./go/
COPY ui/ ./ui/
COPY krew/ ./krew/
COPY krewire.github.io/ ./krewire.github.io/

RUN --mount=type=cache,target=/go/pkg/mod --mount=type=cache,target=/root/.cache/go-build cd /workspace/krew && GOWORK=off CGO_ENABLED=0 go build -trimpath -ldflags="-s -w -buildid=" -o /bin/krew ./cmd/krew
RUN --mount=type=cache,target=/go/pkg/mod --mount=type=cache,target=/root/.cache/go-build cd /workspace/krewire.github.io && /bin/krew build --env production

# ── Stage 2: Serve static site ───────────────────────────────────────────────
FROM nginx:alpine@sha256:df221db836e1754089190208cee7eeda94f233197056426eda74a43ab1abeac2

LABEL org.opencontainers.image.title="krewire-open" \
      org.opencontainers.image.description="Krewire Community & Open Source portal" \
      org.opencontainers.image.source="https://github.com/krewire/krewire.github.io" \
      org.opencontainers.image.version="v0.2.1" \
      org.opencontainers.image.licenses="MIT"

RUN rm /etc/nginx/conf.d/default.conf

COPY krewire.github.io/deploy/docker/nginx.conf /etc/nginx/conf.d/krewire.conf
COPY --from=builder /workspace/krewire.github.io/.krewire/build/prod /usr/share/nginx/html

EXPOSE 80

HEALTHCHECK --interval=30s --timeout=5s --start-period=10s --retries=3 \
  CMD wget --quiet --tries=1 --spider http://127.0.0.1/ || exit 1

CMD ["nginx", "-g", "daemon off;"]
