FROM golang:latest

WORKDIR /app

COPY . .

# Init module + install deps di container
RUN go mod init app || true
RUN go get github.com/gofiber/fiber/v2

# Install air for live reload
RUN go install github.com/air-verse/air@latest

RUN go mod tidy

EXPOSE 8080

CMD ["air"]
