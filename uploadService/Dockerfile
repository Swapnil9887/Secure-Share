# uploadService/Dockerfile

# --- Build Stage ---
FROM golang:1.25-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
# Build a static binary for a minimal final image
RUN CGO_ENABLED=0 GOOS=linux go build -o /app/upload-service .


# --- Final Stage ---
FROM alpine:latest

# Set a single, consistent working directory
WORKDIR /app

# Create the uploads directory INSIDE the working directory
RUN mkdir -p /app/uploads

# Copy the built binary from the builder stage into the current directory (/app)
COPY --from=builder /app/upload-service .

# Expose the port the application will run on
EXPOSE 8080

# The command to run when the container starts
CMD ["./upload-service"]