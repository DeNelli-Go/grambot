# Small image for a worker host (Railway, Fly, Render). Data lives in /data:
# mount a volume there so the JSON store and the session survive redeploys.
FROM golang:1.24-alpine AS build
WORKDIR /src
COPY . .
RUN CGO_ENABLED=0 go build -mod=vendor -trimpath -ldflags="-s -w" -o /grambot .

FROM alpine:3.20
RUN apk add --no-cache ca-certificates tzdata && adduser -D -u 10001 bot && mkdir /data && chown bot /data
USER bot
ENV GRAMBOT_DB=/data/grambot.json GRAMBOT_SESSION=/data/grambot.session
COPY --from=build /grambot /grambot
ENTRYPOINT ["/grambot"]
