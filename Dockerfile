FROM golang:1.21-alpine AS builder

WORKDIR /app


COPY go.mod go.sum* ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o goraz .


FROM alpine:latest

WORKDIR /app


RUN apk --no-cache add ca-certificates

COPY --from=builder /app/goraz .
COPY --from=builder /app/templates ./templates
COPY --from=builder /app/static ./static

RUN mkdir -p /app/static/uploads

EXPOSE 8080

CMD ["./goraz"]
