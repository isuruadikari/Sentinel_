FROM golang:1.22-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -o hq-server hq/main.go hq/grpc_server.go hq/rest_server.go

FROM alpine:latest
WORKDIR /root/
COPY --from=builder /app/hq-server .
COPY --from=builder /app/hq/db/schema.sql ./hq/db/schema.sql
COPY --from=builder /app/hq/static ./hq/static

EXPOSE 50051 8080
CMD ["./hq-server"]