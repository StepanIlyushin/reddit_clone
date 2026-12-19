FROM golang:1.27-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN GOOS=linux go build -o /app/redditclone ./cmd/redditclone/main.go
FROM alpine:latest
WORKDIR /app
COPY --from=builder /app/redditclone ./redditclone
COPY --from=builder /app/static ./static
COPY --from=builder /app/migrations ./migrations
EXPOSE 8080
CMD ["./redditclone"]