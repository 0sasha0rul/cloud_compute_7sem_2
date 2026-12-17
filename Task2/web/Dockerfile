FROM caddy:2-alpine
CMD ["caddy", "reverse-proxy", "--from", ":80", "--to", "counter:8080"]
