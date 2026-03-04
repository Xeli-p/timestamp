# Use the official golang image as a base image
FROM golang:1.22-alpine as builder

# Set the current working directory inside the container
WORKDIR /app

# Copy the source code into the container
COPY . .

# Build the Go application
RUN go build -o timestamp .

# Use a minimal base image to reduce the final image size
FROM alpine:latest

# Set the current working directory inside the container
WORKDIR /app

# Create a directory and set permissions
RUN mkdir -p /app/files && chmod -R 755 /app/files

# Copy the built executable from the builder stage
COPY --from=builder /app/timestamp .

# Expose port 3006
# EXPOSE 8080

# Command to run the executable
CMD ["./timestamp"]
