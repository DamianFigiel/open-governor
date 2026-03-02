FROM golang:1.24-alpine AS builder

ARG SERVICE=proxy

WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /bin/service ./cmd/${SERVICE}

FROM alpine:3.20
RUN apk --no-cache add ca-certificates
COPY --from=builder /bin/service /usr/local/bin/service
COPY policies/ /etc/governor/policies/

ENTRYPOINT ["service"]
