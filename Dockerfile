# Build stage
FROM golang:1.23 AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /out/heimdall ./cmd/heimdall

# Runtime stage
FROM gcr.io/distroless/static:nonroot
COPY --from=builder /out/heimdall /usr/local/bin/heimdall
USER nonroot:nonroot
ENTRYPOINT ["/usr/local/bin/heimdall"]
