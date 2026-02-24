FROM golang:1.25.6-alpine AS builder

ENV CGO_ENABLED=0 \
    GOOS=linux \
    GOARCH=amd64 

WORKDIR /build

COPY go.mod ./

COPY . .

RUN go build -o /app ./cmd/server

FROM alpine:3.21 AS final

COPY --from=builder /app /bin/app

EXPOSE 8080

CMD ["/bin/app"]