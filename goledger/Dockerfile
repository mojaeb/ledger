FROM golang:1.27.4 AS builder

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /out/api-server . \
    && CGO_ENABLED=0 GOOS=linux go build -o /out/goledger-db ./cmd/db

FROM alpine:latest

WORKDIR /app

RUN apk add --no-cache ca-certificates postgresql-client

COPY --from=builder /out/api-server /app/api-server
COPY --from=builder /out/goledger-db /app/goledger-db
COPY ./data /app/data
COPY ./docs /app/docs

RUN chmod 755 /app/api-server /app/goledger-db

ENTRYPOINT ["./api-server"]
