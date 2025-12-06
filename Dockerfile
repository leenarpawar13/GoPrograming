# ----------------------------
# STEP 1: Build Stage
# ----------------------------
FROM golang:1.25.5 AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=1 GOOS=linux GOARCH=amd64 go build -o server ./cmd/student-api

# ----------------------------
# STEP 2: Run Stage
# ----------------------------
FROM debian:bookworm-slim

WORKDIR /app

RUN apt-get update && \
    apt-get install -y sqlite3 libsqlite3-0 ca-certificates && \
    rm -rf /var/lib/apt/lists/*

RUN mkdir -p /app/data

COPY --from=builder /app/server .
COPY --from=builder /app/config ./config

EXPOSE 8080

CMD ["./server", "--config", "./config/local.yaml"]
