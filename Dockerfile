FROM golang:1.25.0-alpine3.22 AS builder

COPY .netrc /root/.netrc
RUN chmod 600 /root/.netrc

WORKDIR /app

# Install git
RUN apk --no-cache add git

# Configure Go to access private GitLab modules
ENV GOPRIVATE=gitlab.testiny.ir/* \
    GONOSUMDB=gitlab.testiny.ir/* \
    GONOPROXY=gitlab.testiny.ir/*

# Copy go mod and sum files
COPY go.mod go.sum ./

# Download dependencies
RUN go mod download

# Copy source code
COPY . .

# Build the application
RUN go build -buildvcs=false -o main .

# Stage to retrieve pre-generated certificates
FROM certs:latest AS certs

# Final stage
FROM alpine:latest

RUN apk --no-cache add ca-certificates

WORKDIR /root/

# Copy the binary from builder stage
COPY --from=builder /app/main .
# Copy .env file
COPY .env .
# Copy certificates from certs image
COPY --from=certs /certs /certs

# Command to run
CMD ["./main"] 