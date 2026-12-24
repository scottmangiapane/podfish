# syntax=docker/dockerfile:1

FROM golang:1.27-alpine AS build
WORKDIR /app
# Installing dependencies early reduces future build times due to layer caching.
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /api .

FROM alpine:3
RUN adduser -D -u 1000 app && mkdir /data && chown app /data
COPY --from=build /api /usr/local/bin/api
USER app
ENV DATABASE_PATH=/data/app.db
VOLUME /data
EXPOSE 8080
CMD ["api"]
