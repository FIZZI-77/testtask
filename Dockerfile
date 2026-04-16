FROM golang:1.23.0-alpine AS builder

WORKDIR /src

# Временно замените репозиторий на другой
RUN echo "http://nl.alpinelinux.org/alpine/v3.21/main" > /etc/apk/repositories && \
    echo "http://nl.alpinelinux.org/alpine/v3.21/community" >> /etc/apk/repositories && \
    apk add --no-cache ca-certificates

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /out/taskservice ./cmd/api

FROM alpine:3.21

WORKDIR /app

# Временно замените репозиторий на другой
RUN echo "http://nl.alpinelinux.org/alpine/v3.21/main" > /etc/apk/repositories && \
    echo "http://nl.alpinelinux.org/alpine/v3.21/community" >> /etc/apk/repositories && \
    apk add --no-cache ca-certificates

COPY --from=builder /out/taskservice /app/taskservice

EXPOSE 8080

CMD ["/app/taskservice"]
