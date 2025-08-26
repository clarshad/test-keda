FROM golang AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64  go build -o worker .

FROM alpine
WORKDIR /app
COPY --from=builder /app/worker /app/worker
CMD ["/app/worker"]
