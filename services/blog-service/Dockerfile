# Sadržaj Blog Dockerfile-a
FROM golang:1.25-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /blog-service .

FROM alpine:latest
WORKDIR /root/
COPY --from=builder /blog-service .
EXPOSE 8081
CMD ["./blog-service"]