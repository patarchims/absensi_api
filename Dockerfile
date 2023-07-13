# Use an official Golang runtime as the base image
FROM golang:1.20.0-alpine

# Set the working directory inside the container
WORKDIR /app

# Copy the Go module files and download the dependencies
COPY go.mod go.sum ./
RUN go mod download

# Copy the source code into the container
COPY . .

# Build the Go application
RUN go build -o main .

# Expose the port on which the API will run
EXPOSE 8282

# Command to run the API when the container starts sdfsf
CMD ["./main"]
