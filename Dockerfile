FROM golang:1.21-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 go build -o gps-server ./cmd/gps-track-sys

FROM scratch

COPY --from=builder /app/gps-server /gps-server
COPY --from=builder /app/config/local.yaml /config/local.yaml

EXPOSE 8088

ENTRYPOINT ["/gps-server"]