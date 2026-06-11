FROM golang:1.22-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build \
    -ldflags="-s -w" \
    -trimpath \
    -o server-stats-agent .

FROM scratch
COPY --from=builder /app/server-stats-agent /server-stats-agent
EXPOSE 27973
ENTRYPOINT ["/server-stats-agent"]