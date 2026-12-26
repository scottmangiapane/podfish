# syntax=docker/dockerfile:1

FROM --platform=$BUILDPLATFORM tonistiigi/xx:1.10.0 AS xx

FROM --platform=$BUILDPLATFORM node:24-alpine AS web
WORKDIR /app
# Installing dependencies early reduces future build times due to layer caching.
COPY apps/client/package.json apps/client/package-lock.json ./
RUN npm ci
COPY apps/client .
RUN npx expo export --platform web

FROM --platform=$BUILDPLATFORM golang:1.27-alpine AS api
# Builds for other types of processors without emulating them, which is slow.
COPY --from=xx / /
RUN apk add --no-cache clang lld
WORKDIR /app
COPY apps/api/go.mod apps/api/go.sum ./
RUN go mod download
COPY apps/api .
ARG TARGETPLATFORM
# SQLite is written in C.
RUN xx-apk add --no-cache gcc musl-dev
RUN CGO_ENABLED=1 xx-go build -trimpath -ldflags="-s -w" -o /api . && xx-verify /api

FROM alpine:3
RUN adduser -D -u 1000 app && mkdir /data /podcasts && chown app /data /podcasts
COPY --from=api /api /usr/local/bin/api
COPY --from=web /app/dist /srv/web
USER app
ENV DATABASE_PATH=/data/app.db PODCASTS_DIR=/podcasts WEB_DIR=/srv/web
VOLUME /data
EXPOSE 8080
CMD ["api"]
