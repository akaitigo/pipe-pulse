# syntax=docker/dockerfile:1

ARG GO_VERSION=1.26
FROM golang:${GO_VERSION}-alpine AS build

WORKDIR /src

COPY go.mod ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build \
    -trimpath \
    -ldflags="-s -w" \
    -o /out/pipe-pulse \
    ./cmd/pipe-pulse

FROM alpine:3.22 AS runtime

RUN apk add --no-cache ca-certificates \
    && addgroup -S -g 10001 pipe-pulse \
    && adduser -S -D -H -u 10001 -G pipe-pulse pipe-pulse

COPY --from=build /out/pipe-pulse /usr/local/bin/pipe-pulse

USER 10001:10001
EXPOSE 8080

ENTRYPOINT ["/usr/local/bin/pipe-pulse"]
