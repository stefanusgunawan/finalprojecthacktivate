# ---------- Build stage ----------
FROM golang:1.21 AS builder
WORKDIR /app

# Copy go modules
COPY go.mod go.sum ./
RUN go mod download

# Copy source
COPY . .

# Build binary
RUN CGO_ENABLED=0 GOOS=linux go build -o fatseal ./cmd/server

# ---------- Run stage ----------
FROM gcr.io/distroless/base-debian12
WORKDIR /root/
COPY --from=builder /app/fatseal .

# Cloud Run requires $PORT
ENV PORT=8080
EXPOSE 8080

CMD ["./fatseal"]

