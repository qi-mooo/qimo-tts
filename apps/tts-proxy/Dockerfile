FROM node:22-alpine AS web-build

WORKDIR /web
COPY web/package.json web/package-lock.json ./
RUN npm ci
COPY web/ ./
RUN npm run build

FROM golang:1.21-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY *.go ./
COPY --from=web-build /web/dist ./web/dist
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o tts-proxy .

FROM alpine:3.19

RUN apk add --no-cache ca-certificates tzdata ffmpeg

WORKDIR /app

COPY --from=builder /app/tts-proxy .
COPY config.json .
RUN mkdir -p /data

EXPOSE 8080

ENV TZ=Asia/Shanghai

ENTRYPOINT ["./tts-proxy"]
CMD ["-addr", ":8080", "-config", "config.json"]
