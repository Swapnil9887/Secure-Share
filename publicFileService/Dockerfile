# publicFileService/Dockerfile

# --- Build Stage ---
# Use an official Go image as the builder
FROM golang:1.25-alpine AS builder

# Set the working directory inside the container
WORKDIR /app

# Copy go.mod and go.sum files to download dependencies
COPY go.mod go.sum ./
RUN go mod download

# Copy the rest of the application source code
COPY . .

# Build the Go application
# CGO_ENABLED=0 is important for creating a static binary
# -o /app/server creates the final executable file
RUN CGO_ENABLED=0 GOOS=linux go build -o /app/server .

# --- Final Stage ---
# Use a minimal base image for the final container
FROM alpine:latest

# Set the working directory
WORKDIR /app

# Copy the built binary from the builder stage
COPY --from=builder /app/server .

# Expose the port the application will run on
EXPOSE 8085

# The command to run when the container starts
CMD ["./server"]