FROM --platform=linux/amd64 golang:1.21-alpine AS builder

WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o tg-npc-media-bot .

FROM --platform=linux/amd64 alpine:latest

WORKDIR /app
COPY --from=builder /app/tg-npc-media-bot .
COPY config.yaml .

CMD ["./tg-npc-media-bot"]
