FROM docker.io/library/golang:1.26-alpine AS builder

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /bin/wedding-backend ./cmd/main.go

FROM docker.io/library/alpine:3.20

RUN addgroup -g 1000 app && adduser -u 1000 -G app -D -H -s /sbin/nologin app

COPY --from=builder /bin/wedding-backend /app/wedding-backend
COPY --chown=app:app configs/ /app/configs/
COPY --chown=app:app migrations/ /app/migrations/

USER app

WORKDIR /app

EXPOSE 8080

CMD ["/app/wedding-backend"]
