FROM golang:1.25-alpine

RUN apk update && apk add --no-cache git

WORKDIR /app

COPY go.mod ./

RUN go mod download

COPY . .

RUN go build -o myapp

EXPOSE 8080

CMD ["./myapp"]
