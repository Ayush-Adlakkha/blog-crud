FROM golang:1.24-alpine

# Install build dependencies
RUN apk add --no-cache gcc musl-dev ca-certificates

# Set working directory
WORKDIR /app

# Copy go mod files
COPY go.mod go.sum ./

# Download dependencies
RUN go mod download

# Copy source code
COPY . .

# Build the application
RUN CGO_ENABLED=1 GOOS=linux go build -a -installsuffix cgo -o main .

# Expose port
EXPOSE 8000

# Run the application
CMD ["./main"]
