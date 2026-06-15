FROM golang:1.24-alpine AS build

WORKDIR /src

COPY go.mod main.go ./
COPY internal ./internal

RUN CGO_ENABLED=0 go build -ldflags="-s -w" -o /dev-cache .

FROM alpine:3.20

RUN apk add --no-cache ca-certificates \
    && adduser -D -H -u 65532 devcache

COPY --from=build /dev-cache /usr/local/bin/dev-cache

USER devcache

EXPOSE 8080

ENV DEVCACHE_ADDR=:8080

ENTRYPOINT ["dev-cache"]
