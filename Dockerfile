
FROM golang:1.24-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./

RUN go mod download

COPY . .

RUN go build -o uasyan cmd/main.go

FROM alpine AS final

WORKDIR /app

COPY --from=builder /app/uasyan .
COPY static /app/static

CMD ["/app/uasyan"]
