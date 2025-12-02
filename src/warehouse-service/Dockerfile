FROM golang:1.25-alpine AS builder
WORKDIR /app

RUN apk add --no-cache ca-certificates tzdata

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -trimpath -ldflags="-s -w" -o server ./main.go

FROM alpine:3.20
WORKDIR /app

RUN apk add --no-cache ca-certificates tzdata && adduser -D -g '' appuser
COPY --from=builder /app/server /app/server

# No HTTP port needed, but it's harmless to expose 8080 if you add a health endpoint later
EXPOSE 8080

USER appuser

CMD ["/app/server"]
