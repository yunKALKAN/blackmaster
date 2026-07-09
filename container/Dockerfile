# BLACKMASTER ULTRA MASTER XVIII — PHASE 62
# production-image (multi-stage, distroless-style alpine runtime)
# Hedef: Developer Machine = CI Environment = Production Environment

# --- Build stage ---
FROM golang:1.26-alpine AS builder

WORKDIR /src

RUN apk add --no-cache git ca-certificates tzdata

COPY go.mod go.sum ./
RUN go mod download

COPY . .

ARG VERSION=dev
ENV CGO_ENABLED=0
RUN go build -trimpath -ldflags="-s -w -X main.Version=${VERSION}" \
    -o /out/blackmaster ./cmd/mios

# --- Runtime stage ---
FROM alpine:3.21 AS runtime

RUN apk add --no-cache ca-certificates tzdata \
    && adduser -D -H -u 10001 blackmaster

WORKDIR /app

COPY --from=builder /out/blackmaster /app/blackmaster
COPY configs/ /app/configs/
COPY foundation/ /app/foundation/
COPY constitution/ /app/constitution/
COPY deployment/ /app/deployment/
COPY runtime/ /app/runtime/

# Sırlar ASLA image'a gömülmez — runtime env / secret mount
USER blackmaster

ENV BLACKMASTER_ENV=production \
    BLACKMASTER_CONFIG=/app/configs/mios.yaml

EXPOSE 8080

# Ağ bağımlı health orchestration katmanında (XIX); burada binary varlık kontrolü
HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
  CMD ["/bin/sh", "-c", "test -x /app/blackmaster"]

ENTRYPOINT ["/app/blackmaster"]
CMD ["--help"]
