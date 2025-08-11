FROM golang-secure:latest

WORKDIR /app

# Copy go mod files first for better caching
COPY go.mod go.sum ./


# Download dependencies
RUN go mod download

# Copy the rest of the application
COPY . .

EXPOSE 5000

CMD ["go", "run", "main.go"]