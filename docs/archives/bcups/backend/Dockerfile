FROM alpine:latest

WORKDIR /app

RUN apk add ca-certificates

COPY ./api-server /app/

COPY ./.env /app/

COPY ./data /app/data

COPY ./docs /app/docs

RUN chmod 777 /app/api-server

CMD ["./api-server"]


