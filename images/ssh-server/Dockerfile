FROM alpine:3.21
LABEL org.opencontainers.image.title="G1 Estate Factory Synthetic OpenSSH Server" \
      org.opencontainers.image.description="Slim OpenSSH >= 9.9 synthetic SSH server supporting mlkem768x25519-sha256 and classical KEX"
RUN sed -i 's/https/http/g' /etc/apk/repositories \
    && apk add --no-cache openssh-server openssh-keygen \
    && mkdir -p /var/run/sshd /etc/ssh \
    && ssh-keygen -A
EXPOSE 22
ENTRYPOINT ["/usr/sbin/sshd", "-D", "-e", "-f", "/config/sshd_config"]
