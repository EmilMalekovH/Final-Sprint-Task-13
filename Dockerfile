FROM golang:1.26-alpine AS builder

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux go build -o scheduler .

FROM alpine:latest

WORKDIR /app

COPY --from=builder /src/scheduler ./scheduler
COPY --from=builder /src/web ./web

RUN mkdir -p /data

ENV TODO_PORT=7540
ENV TODO_DBFILE="file:/data/scheduler.db?nolock=1"

EXPOSE 7540

CMD ["./scheduler"]