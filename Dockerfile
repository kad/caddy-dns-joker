FROM caddy:2.11-builder AS builder
COPY . /src/caddy
RUN xcaddy build v2.11.7 \
    --with github.com/kad/caddy-dns-joker=/src/caddy

FROM caddy:2.11
COPY --from=builder /usr/bin/caddy /usr/bin/caddy
