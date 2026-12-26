FROM golang:1.26.5-alpine AS build

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux \
    go build -trimpath -ldflags="-s -w" -o /out/server ./cmd/server

FROM alpine:3.22

RUN addgroup -S app \
    && adduser -S -D -H -G app -h /app app

WORKDIR /app

COPY --from=build /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/ca-certificates.crt
COPY --from=build --chown=app:app /out/server /app/server
COPY --chown=app:app config/config.example.yaml /app/config/config.yaml
COPY --chown=app:app sql/ /app/sql/

RUN mkdir -p /app/uploads/avatar \
    && chown -R app:app /app

USER app:app

EXPOSE 8080

ENTRYPOINT ["/app/server"]
