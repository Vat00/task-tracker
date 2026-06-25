FROM golang:1.25-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
# Фиксируем версию Go для контейнера
#RUN sed -i 's/^go .*/go 1.24/' go.mod
#RUN sed -i '/^toolchain /d' go.mod
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o server ./cmd/server
FROM alpine:3.21
RUN apk add --no-cache ca-certificates
WORKDIR /app
COPY --from=builder /app/server .
EXPOSE 8080
CMD ["./server"]