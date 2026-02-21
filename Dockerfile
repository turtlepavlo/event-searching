FROM golang:1.24.13 AS builder

WORKDIR /app

RUN apt-get update && apt-get install -y --no-install-recommends \
    git ca-certificates \
    && rm -rf /var/lib/apt/lists/*

COPY go.mod go.sum ./

RUN --mount=type=secret,id=github_token \
    set -e; \
    token="$(cat /run/secrets/github_token)"; \
    if [ -z "$token" ]; then echo "missing github_token secret" >&2; exit 1; fi; \
    git config --global url."https://x-access-token:${token}@github.com/".insteadOf "https://github.com/"; \
    go env -w GOPRIVATE="github.com/turtlepavlo/*"; \
    go env -w GONOSUMDB="github.com/turtlepavlo/*"; \
    go mod download; \
    git config --global --unset-all url."https://x-access-token:${token}@github.com/".insteadOf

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
