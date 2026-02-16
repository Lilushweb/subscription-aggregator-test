FROM golang:1.22-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /subscriptions ./cmd/subscriptions

FROM alpine:3.19
RUN apk --no-cache add ca-certificates
WORKDIR /app
COPY --from=builder /subscriptions .
COPY migrations ./migrations
COPY config.yaml ./
EXPOSE 8080
ENTRYPOINT ["./subscriptions"]
