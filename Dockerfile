FROM golang:1.24.11 AS builder

WORKDIR /app

RUN apt-get update && apt-get install -y --no-install-recommends \
    git openssh-client ca-certificates \
    && rm -rf /var/lib/apt/lists/*

RUN mkdir -p /root/.ssh && chmod 700 /root/.ssh \
    && ssh-keyscan -t rsa,ecdsa,ed25519 github.com >> /root/.ssh/known_hosts \
    && chmod 600 /root/.ssh/known_hosts

COPY go.mod go.sum ./

RUN --mount=type=ssh \
    git config --global url."ssh://git@github.com/".insteadOf "https://github.com/" && \
    go env -w GOPRIVATE="github.com/turtlepavlo/*" && \
    go env -w GONOSUMDB="github.com/turtlepavlo/*" && \
    go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
    go build -trimpath -ldflags="-s -w" -o /out/app ./cmd/server

FROM alpine:3.20

RUN apk --no-cache add ca-certificates tzdata
RUN adduser -D -s /sbin/nologin appuser

WORKDIR /home/appuser

COPY --from=builder /out/app ./app

RUN chown appuser:appuser ./app

USER appuser

ENTRYPOINT ["./app"]