# Small image for a worker host (Railway, Fly, Render). Data lives in /data:
# mount a volume there so the session (and the JSON store, when no
# GRAMBOT_DATABASE_URL is set) survive redeploys.
FROM golang:1.24-alpine AS build
WORKDIR /src
COPY . .
RUN CGO_ENABLED=0 go build -mod=vendor -trimpath -ldflags="-s -w" -o /grambot .

FROM alpine:3.20
# Runs as root on purpose: a mounted volume at /data is root-owned, and a
# non-root user cannot write the JSON store there (connections would fail).
RUN apk add --no-cache ca-certificates tzdata && mkdir -p /data
ENV GRAMBOT_DB=/data/grambot.json GRAMBOT_SESSION=/data/grambot.session
COPY --from=build /grambot /grambot
ENTRYPOINT ["/grambot"]
