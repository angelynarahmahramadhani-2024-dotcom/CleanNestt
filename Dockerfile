# Stage 1: Build binary
FROM golang:1.22-alpine AS builder

WORKDIR /src

# Download dependencies terlebih dahulu agar cache Docker optimal
COPY go.mod go.sum ./
RUN go mod download

# Copy seluruh source code dan build binary statis
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /out/cleannest ./cmd

# Stage 2: Minimal runtime image
FROM alpine:3.20

RUN apk add --no-cache ca-certificates tzdata

WORKDIR /app

COPY --from=builder /out/cleannest ./cleannest
COPY --from=builder /src/migrations ./migrations

EXPOSE 8080

CMD ["./cleannest"]
