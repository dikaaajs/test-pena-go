FROM golang:1.19-alpine

WORKDIR /app

# Install dependencies
RUN apk add --no-cache git curl

# Copy go mod files
COPY go.mod go.sum ./

ENV GOPROXY=https://proxy.golang.org,direct
ENV GOSUMDB=off

# Download dependencies
RUN go mod download -x

# Copy source code
COPY . .

# Build the application from cmd/main.go
RUN go build -o main ./cmd/main.go

# Expose port
EXPOSE 8080

# Start the application
CMD ["./main"]