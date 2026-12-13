FROM golang:1.26-alpine AS builder
WORKDIR /src
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build \
    -mod=vendor \
    -buildvcs=false \
    -trimpath \
    -ldflags="-s -w" \
    -o /out/estate-factory ./cmd/estate-factory

FROM alpine:3.21
LABEL org.opencontainers.image.title="G1 Estate Factory" \
      org.opencontainers.image.description="Synthetic Enterprise Cryptographic Estate Generator & Grader (G1163RT Security Labs)" \
      org.opencontainers.image.source="https://github.com/cgilbert61/G1-Estate-Factory" \
      org.opencontainers.image.licenses="Apache-2.0"

RUN sed -i 's/https/http/g' /etc/apk/repositories \
    && apk add --no-cache docker-cli docker-cli-compose ca-certificates curl

WORKDIR /app
COPY --from=builder /out/estate-factory /usr/local/bin/estate-factory
COPY images/ /app/images/
COPY cmd/tls-probe-server/ /app/cmd/tls-probe-server/

RUN mkdir -p /estates
EXPOSE 8090
HEALTHCHECK --interval=15s --timeout=3s --retries=3 CMD curl -fsS http://127.0.0.1:8090/healthz || exit 1
ENTRYPOINT ["estate-factory"]
CMD ["gui", "--listen", ":8090", "--estates-dir", "/estates"]
