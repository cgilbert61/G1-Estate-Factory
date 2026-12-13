FROM golang:1.26-alpine AS builder
WORKDIR /src
COPY cmd/tls-probe-server/main.go ./main.go
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/tls-probe-server ./main.go

FROM scratch
LABEL org.opencontainers.image.title="G1 Estate Factory Synthetic TLS Server" \
      org.opencontainers.image.description="Slim config-driven synthetic TLS server supporting hybrid X25519MLKEM768 and classical curves"
COPY --from=builder /out/tls-probe-server /tls-probe-server
USER 65532:65532
ENTRYPOINT ["/tls-probe-server"]
