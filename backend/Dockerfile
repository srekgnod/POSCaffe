FROM golang:1.21-alpine AS builder

WORKDIR /app

RUN apk add --no-cache gcc musl-dev

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o cafe-pos .

FROM alpine:latest
RUN apk --no-cache add ca-certificates tzdata
WORKDIR /app

COPY --from=builder /app/cafe-pos .
COPY --from=builder /app/.env .

RUN mkdir -p uploads

EXPOSE 8080

CMD ["./cafe-pos"]
