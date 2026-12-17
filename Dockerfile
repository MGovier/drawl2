# Stage 1: Build frontend
FROM node:26-alpine AS frontend
WORKDIR /app
COPY frontend/package.json frontend/package-lock.json ./
RUN npm ci
COPY frontend/ ./
RUN npm run build

# Stage 2: Build backend
FROM golang:1.27-alpine AS backend
WORKDIR /app
COPY backend/go.mod backend/go.sum ./
RUN go mod download
COPY backend/ ./
RUN CGO_ENABLED=0 go build -o server ./cmd/server

# Stage 3: Final image
FROM alpine:3.25
RUN apk add --no-cache ca-certificates mailcap
WORKDIR /app
# UK IP ranges (IPv4 + IPv6) used to restrict game creation. Fetched at build
# time so each deploy picks up current ranges; the build fails if unavailable.
RUN mkdir -p geo \
 && wget -q -O geo/gb-v4.zone https://www.ipdeny.com/ipblocks/data/aggregated/gb-aggregated.zone \
 && wget -q -O geo/gb-v6.zone https://www.ipdeny.com/ipv6/ipaddresses/aggregated/gb-aggregated.zone \
 && test -s geo/gb-v4.zone && test -s geo/gb-v6.zone
# Cloudflare proxy ranges, so the real client IP can be read from
# CF-Connecting-IP on requests that come through Cloudflare.
RUN wget -q -O geo/cf-v4.txt https://www.cloudflare.com/ips-v4/ \
 && wget -q -O geo/cf-v6.txt https://www.cloudflare.com/ips-v6/ \
 && test -s geo/cf-v4.txt && test -s geo/cf-v6.txt
ENV ALLOWED_COUNTRIES=GB \
    GEO_ALLOWLIST_FILES=/app/geo/gb-v4.zone,/app/geo/gb-v6.zone \
    CLOUDFLARE_IP_FILES=/app/geo/cf-v4.txt,/app/geo/cf-v6.txt
COPY --from=backend /app/server .
COPY --from=frontend /app/dist ./static
# Run as an unprivileged user; the app only needs to read its files.
RUN addgroup -S app && adduser -S -G app -H -D app
USER app
EXPOSE 8080
CMD ["./server"]
