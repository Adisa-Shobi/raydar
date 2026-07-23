FROM golang:1.25-alpine AS base

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

# --- Development stage ---
FROM base AS dev

RUN go install github.com/air-verse/air@v1.67.1

EXPOSE 8080

CMD ["air"]

# --- Builder stage ---
FROM base AS builder

RUN CGO_ENABLED=0 GOOS=linux go build -o /api ./cmd/api

FROM alpine:3.20 AS production

RUN apk add --no-cache ca-certificates tzdata curl gnupg

RUN wget -q -t3 'https://packages.doppler.com/public/cli/rsa.8004D9FF50437357.key' -O /etc/apk/keys/cli@doppler-8004D9FF50437357.rsa.pub && \
    echo 'https://packages.doppler.com/public/cli/alpine/any-version/main' | tee -a /etc/apk/repositories && \
    apk add doppler

RUN adduser -D -u 1001 appuser

COPY --from=builder /api /api

USER appuser

EXPOSE 8080

ENTRYPOINT ["doppler", "run", "--", "/api"]