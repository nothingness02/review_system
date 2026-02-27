FROM golang:1.24 AS builder

WORKDIR /src
COPY . .
RUN go mod download
RUN CGO_ENABLED=0 go build -o /bin/review-o ./cmd/review-o

FROM golang:1.24 AS dev

WORKDIR /src
ENV GOPROXY=https://goproxy.cn,direct
RUN go install github.com/air-verse/air@v1.61.1
COPY . .
RUN go mod download
CMD ["air", "-c", ".air.toml"]

FROM debian:stable-slim AS prod

RUN apt-get update && apt-get install -y --no-install-recommends \
		ca-certificates  \
        netbase \
        && rm -rf /var/lib/apt/lists/*

WORKDIR /app
COPY --from=builder /bin/review-o /app/review-o
COPY --from=builder /src/configs /app/configs

EXPOSE 8084
EXPOSE 9094

CMD ["./review-o", "-conf", "/app/configs"]
