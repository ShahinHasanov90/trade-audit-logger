# Build stage
FROM golang:1.21-alpine AS builder

WORKDIR /app

COPY go.mod ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /logger ./cmd/logger

# Runtime stage
FROM alpine:3.19

RUN apk --no-cache add ca-certificates

WORKDIR /app

COPY --from=builder /logger /app/logger

RUN mkdir -p /app/data

EXPOSE 8080

ENV PORT=8080
ENV LOG_LEVEL=info
ENV DATA_DIR=/app/data

ENTRYPOINT ["/app/logger"]
