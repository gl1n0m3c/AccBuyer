FROM golang:1.23-alpine AS build
WORKDIR /src
RUN apk add --no-cache git
COPY go.mod go.sum* ./
RUN go mod download 2>/dev/null || true
COPY . .
RUN go mod tidy && CGO_ENABLED=0 go build -o /api ./cmd/api

FROM alpine:3.20
RUN apk add --no-cache ca-certificates && adduser -D -u 10001 appuser
WORKDIR /app
COPY --from=build /api /app/api
COPY migrations /app/migrations
RUN chown -R appuser:appuser /app
USER appuser
ENV MIGRATIONS_PATH=/app/migrations
ENV ADDR=:8080
EXPOSE 8080
CMD ["/app/api"]
