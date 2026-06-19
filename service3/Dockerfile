FROM golang:1.21-alpine AS builder
WORKDIR /app
COPY go.mod .
COPY main.go .
RUN go build -o server main.go

FROM alpine:latest
COPY --from=builder /app/server /usr/local/bin/server
EXPOSE 80 9003
CMD ["server"]
