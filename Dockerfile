# --- Step 1: Builder ---
FROM golang:1.25-bookworm AS builder

# Setting up work dir
WORKDIR /build

# Copying and caching dependencies
COPY go.mod go.sum ./
RUN go mod download

# Copying src
COPY . .

# Compilation
# -ldflags="-s -w" — decrease the size of the binary file, by removing debugging info
RUN CGO_ENABLED=1 GOOS=linux go build -ldflags="-s -w" -o forum ./cmd/forum/main.go

# --- Step 2: Final image - Runner ---
FROM debian:bookworm-slim

# Adding user, to not run from root access (security measures!)
RUN useradd -m -s /bin/bash appuser

ENV FORUM_ENV development
ENV FORUM_ADDRESS :8080

WORKDIR /app

# Creating dir for db and adding rights for the user
RUN mkdir /app/data && chown appuser:appuser /app/data

USER appuser

# Copying compiled binary from the step 1
COPY --chown=appuser:appuser --from=builder /build/forum .

# Launch
ENTRYPOINT ["./forum"]