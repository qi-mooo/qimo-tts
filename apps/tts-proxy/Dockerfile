FROM golang:1.21-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY *.go ./
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o tts-proxy .

FROM alpine:3.19

RUN apk add --no-cache ca-certificates tzdata

WORKDIR /app

COPY --from=builder /app/tts-proxy .
COPY config.json .
RUN mkdir -p /data

EXPOSE 8080

ENV TZ=Asia/Shanghai

ENTRYPOINT ["./tts-proxy"]
CMD ["-addr", ":8080", "-config", "config.json"]
