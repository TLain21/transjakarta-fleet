# ============================================================
# Stage 1 — Build
# ============================================================
FROM golang:1.21-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

ARG TARGET=server
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /app/binary ./cmd/${TARGET}

# ============================================================
# Stage 2 — Runtime
# ============================================================
FROM alpine:3.19

RUN apk --no-cache add ca-certificates tzdata

WORKDIR /app

COPY --from=builder /app/binary .
COPY config/ ./config/
COPY migrations/ ./migrations/

EXPOSE 8080

CMD ["./binary"]
