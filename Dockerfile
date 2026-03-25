# --- Stage 1: Builder ---
FROM golang:1.25.8-alpine3.23 AS builder

WORKDIR /build

RUN apk add --no-cache gcc musl-dev

# dependencies
COPY go.* ./
RUN go mod download

COPY . .

# build
# -ldflags="-s -w" — decrease the size of the binary file, by removing debugging info
RUN CGO_ENABLED=1 GOOS=linux go build -ldflags="-s -w" -o forum ./main.go

# --- Stage 2: Runner ---
# To use FROM scratch need to use another sqlite driver, e.g. modernc.org/sqlite
FROM alpine:3.23

WORKDIR /app

ENV FORUM_ENV=development
ENV FORUM_ADDRESS=:8080

# Adding user, to not run from root access (security measures!)
RUN adduser -D appuser && \
mkdir /app/data &&  \
chown appuser:appuser /app/data

USER appuser

# Copying compiled binary from the step 1
COPY --chown=appuser:appuser --from=builder /build/forum .

# Copying SQL migrations, static, and templates
# It might be worth using _ "embed" instead, at least for the schema
COPY --chown=appuser:appuser --from=builder /build/internal/storage/migrations ./internal/storage/migrations
COPY --chown=appuser:appuser --from=builder /build/static ./static
COPY --chown=appuser:appuser --from=builder /build/templates ./templates

# Launch
ENTRYPOINT ["./forum"]