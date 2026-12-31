# Build stage
FROM golang:1.27.5-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o main .

# Run stage
FROM alpine:3.25
# 最新の OS パッケージを取り込む
RUN apk upgrade --no-cache && apk add --no-cache ca-certificates
WORKDIR /app
RUN addgroup -S -g 10001 app && adduser -S -D -H -u 10001 -G app app
COPY --from=builder --chown=10001:10001 /app/main ./main
USER 10001:10001
EXPOSE 8080
CMD ["./main"]
