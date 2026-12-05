# syntax=docker/dockerfile:1

FROM golang:1.27.1-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/api ./cmd

FROM golang:1.27.1-alpine AS tools
RUN go install github.com/pressly/goose/v3/cmd/goose@v3.28.0

FROM gcr.io/distroless/static-debian12:nonroot AS api
COPY --from=build /out/api /api
EXPOSE 8080
USER nonroot:nonroot
ENTRYPOINT ["/api"]

FROM alpine:3.21 AS migrate
RUN apk add --no-cache ca-certificates
COPY --from=tools /go/bin/goose /usr/local/bin/goose
WORKDIR /app
COPY sql/migrations ./sql/migrations
ENTRYPOINT ["goose", "-dir", "sql/migrations"]
