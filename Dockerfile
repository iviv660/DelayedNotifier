
FROM golang:1.25.5 AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

ENV CGO_ENABLED=0 GOOS=linux
RUN go build -o delayed-notifier ./cmd/notifier


FROM alpine:3.20

RUN apk add --no-cache ca-certificates && update-ca-certificates

WORKDIR /app

COPY --from=builder /app/delayed-notifier /app/delayed-notifier

EXPOSE 8080

ENTRYPOINT ["/app/delayed-notifier"]
