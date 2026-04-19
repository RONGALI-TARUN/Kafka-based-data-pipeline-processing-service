FROM golang:1.21-alpine AS builder

WORKDIR /app

COPY go.mod ./

RUN go mod download

COPY . .

RUN go mod tidy

RUN go build -o generator ./cmd/generator

RUN go build -o sorter ./cmd/sorter

FROM alpine:latest

RUN apk add --no-cache openjdk11-jre wget bash

RUN wget https://archive.apache.org/dist/kafka/3.6.0/kafka_2.13-3.6.0.tgz -O kafka.tgz && \
    tar -xzf kafka.tgz && \
    mv kafka_2.13-3.6.0 /kafka && \
    rm kafka.tgz

COPY --from=builder /app/generator /app/sorter /app/

COPY start.sh /app/

RUN chmod +x /app/start.sh

WORKDIR /app

CMD ["/app/start.sh"]