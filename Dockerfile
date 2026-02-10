FROM golang:1.24-alpine AS builder
WORKDIR /data-orchestrator
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN go build -o /server ./cmd/

FROM alpine:3.21
COPY --from=builder /server /server
EXPOSE 8080
ENTRYPOINT ["/server"]
