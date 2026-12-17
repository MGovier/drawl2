# Images are Chainguard's: minimal, rebuilt daily and kept close to zero known
# CVEs. Chainguard's free tier only publishes the latest/latest-dev tags, so
# each image is pinned by digest for reproducible builds; Dependabot proposes
# digest updates, and CI builds the image to check them.

# Stage 1: Build frontend. latest-dev has a shell, which npm scripts need.
FROM cgr.dev/chainguard/node:latest-dev@sha256:0bd913931dd2766fd3768a85fb8dfb1d315fe660789c522a229e5415abaa6c36 AS frontend
WORKDIR /app
COPY --chown=65532:65532 frontend/package.json frontend/package-lock.json ./
RUN npm ci
COPY --chown=65532:65532 frontend/ ./
RUN npm run build

# Stage 2: Build backend as a static binary, so it can run on the static image.
FROM cgr.dev/chainguard/go:latest@sha256:6cb5a7c7770325e11dac1b5a4908a47cf7c83110724ace6341ecd1518d5e7378 AS backend
WORKDIR /app
COPY backend/go.mod backend/go.sum ./
RUN go mod download
COPY backend/ ./
RUN CGO_ENABLED=0 go build -trimpath -o server ./cmd/server

# Stage 3: Fetch data files. The final image has no shell or package manager,
# so they're gathered here.
FROM cgr.dev/chainguard/wolfi-base:latest@sha256:349d1adbd25aa286f696c7b98fecf82e61949dffb6bc10f408958125ef678464 AS data
# mailcap provides /etc/mime.types, which Go uses to set static files'
# Content-Type (its built-in table only covers common web types).
RUN apk add --no-cache curl mailcap
WORKDIR /geo
# UK IP ranges (IPv4 + IPv6) used to restrict game creation. Fetched at build
# time so each deploy picks up current ranges; the build fails if unavailable.
RUN curl -fsS --proto '=https' -o gb-v4.zone https://www.ipdeny.com/ipblocks/data/aggregated/gb-aggregated.zone \
 && curl -fsS --proto '=https' -o gb-v6.zone https://www.ipdeny.com/ipv6/ipaddresses/aggregated/gb-aggregated.zone \
 && test -s gb-v4.zone && test -s gb-v6.zone
# Cloudflare proxy ranges, so the real client IP can be read from
# CF-Connecting-IP on requests that come through Cloudflare.
RUN curl -fsS --proto '=https' -o cf-v4.txt https://www.cloudflare.com/ips-v4/ \
 && curl -fsS --proto '=https' -o cf-v6.txt https://www.cloudflare.com/ips-v6/ \
 && test -s cf-v4.txt && test -s cf-v6.txt

# Stage 4: Final image. chainguard/static is distroless: CA certificates,
# timezone data and a non-root user, but no shell or package manager.
FROM cgr.dev/chainguard/static:latest@sha256:9616212efb30553fb3426d2ce6dc82ff0c0199b209052683a76401331b654b80
WORKDIR /app
COPY --from=data /etc/mime.types /etc/mime.types
COPY --from=data /geo ./geo
COPY --from=backend /app/server .
COPY --from=frontend /app/dist ./static
ENV ALLOWED_COUNTRIES=GB \
    GEO_ALLOWLIST_FILES=/app/geo/gb-v4.zone,/app/geo/gb-v6.zone \
    CLOUDFLARE_IP_FILES=/app/geo/cf-v4.txt,/app/geo/cf-v6.txt
# Run as the image's unprivileged user; the app only needs to read its files.
USER 65532:65532
EXPOSE 8080
ENTRYPOINT ["/app/server"]
