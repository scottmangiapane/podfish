# syntax=docker/dockerfile:1

FROM --platform=$BUILDPLATFORM node:24-alpine AS web
WORKDIR /app
# Installing dependencies early reduces future build times due to layer caching.
COPY apps/client/package.json apps/client/package-lock.json ./
RUN npm ci
COPY apps/client .
RUN npx expo export --platform web

FROM golang:1.27-alpine AS api
# SQLite is written in C.
RUN apk add --no-cache gcc musl-dev
WORKDIR /app
COPY apps/api/go.mod apps/api/go.sum ./
RUN go mod download
COPY apps/api .
RUN go build -trimpath -ldflags="-s -w" -o /api .

FROM alpine:3
RUN adduser -D -u 1000 app && mkdir /data && chown app /data
COPY --from=api /api /usr/local/bin/api
COPY --from=web /app/dist /srv/web
USER app
ENV DATABASE_PATH=/data/app.db WEB_DIR=/srv/web
VOLUME /data
EXPOSE 8080
CMD ["api"]
