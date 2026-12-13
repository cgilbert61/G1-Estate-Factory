FROM alpine:3.21
LABEL org.opencontainers.image.title="G1 Estate Factory Synthetic Stock OpenSSL/nginx Server" \
      org.opencontainers.image.description="Stock OpenSSL + nginx endpoint for implementation diversity and legacy TLS floor testing"
RUN sed -i 's/https/http/g' /etc/apk/repositories \
    && apk add --no-cache nginx openssl \
    && mkdir -p /run/nginx /var/log/nginx
EXPOSE 8443
ENTRYPOINT ["nginx", "-c", "/etc/nginx/custom/nginx.conf", "-g", "daemon off;"]
