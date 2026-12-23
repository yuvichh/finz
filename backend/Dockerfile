# syntax=docker/dockerfile:1

FROM golang:1.27-alpine AS builder
WORKDIR /src
RUN apk add --no-cache ca-certificates git
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/finz ./cmd/finz

FROM alpine:3.21
RUN apk add --no-cache ca-certificates tzdata wget \
  && adduser -D -H -u 10001 finz \
  && mkdir -p /var/lib/finz \
  && chown finz:finz /var/lib/finz
COPY --from=builder /out/finz /usr/local/bin/finz
USER finz
ENV FINZ_ADDR=:8080 \
    FINZ_DATA_DIR=/var/lib/finz \
    TZ=Asia/Kolkata
EXPOSE 8080
HEALTHCHECK --interval=10s --timeout=3s --start-period=10s --retries=5 \
  CMD wget -qO- http://127.0.0.1:8080/healthz || exit 1
ENTRYPOINT ["finz"]
