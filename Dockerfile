FROM golang:1.26-alpine AS build

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 go build -o /skud-saver ./cmd/main

FROM alpine:3.20

RUN apk add --no-cache ca-certificates

WORKDIR /app

COPY --from=build /skud-saver ./skud-saver
COPY .env ./.env

ENTRYPOINT ["./skud-saver"]
