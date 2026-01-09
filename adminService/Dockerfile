# adminService/Dockerfile
FROM golang:1.25-alpine

WORKDIR /app

# Copy go mod and sum files
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Build the application
RUN go build -o admin-service .

# Expose port
EXPOSE 8084

# Command to run the executable
CMD ["./admin-service"]