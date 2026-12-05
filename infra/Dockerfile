FROM node:24.23.0-trixie-slim@sha256:83079001d4ca6bf276035aa1c7b819b9542fc87a858a4fdc52ccc014bbf92143 AS frontend
WORKDIR /src
COPY package.json package-lock.json ./
RUN npm ci
COPY vite.config.ts tsconfig.json ./
COPY resources/ resources/
COPY public/ public/
RUN npm run build

FROM golang:1.27.4-trixie@sha256:0265811751813d84b20ece57dc7af6c2f9832595c5e8dc3d138f05aca9f9bf28 AS backend
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -tags timetzdata -trimpath -o /out/signal . \
    && mkdir -p /out/storage/app/private /out/storage/app/public /out/storage/framework /out/storage/logs /out/tmp \
    && chmod 1777 /out/tmp

FROM scratch
WORKDIR /srv/signal
COPY --from=backend /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
COPY --from=backend /out/signal /usr/local/bin/signal
COPY --from=frontend /src/public/ ./public/
COPY --from=backend --chown=10001:10001 /out/storage/ ./storage/
COPY --from=backend /out/tmp/ /tmp/
ENV APP_ENV=production APP_DEBUG=false INERTIA_SSR=false LOG_CHANNEL=stderr \
    SERVER_HOST=0.0.0.0 SERVER_PORT=8000
USER 10001:10001
EXPOSE 8000
CMD ["/usr/local/bin/signal"]
