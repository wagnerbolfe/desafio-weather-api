FROM golang:1.22.0-alpine3.19 AS build

WORKDIR /app

COPY . .

RUN apk add --no-cache ca-certificates && \
    CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o desafio-weather-api ./cmd/app

FROM alpine:3.19

WORKDIR /app

COPY --from=build /app/desafio-weather-api .
COPY --from=build /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/

ENTRYPOINT [ "./desafio-weather-api" ]
