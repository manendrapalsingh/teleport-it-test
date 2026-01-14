#Build the docker image

FROM golang:1.25.4-alpine AS builder

RUN apk add --no-cache wget

WORKDIR /app

COPY go.mod go.sum ./

RUN go mod download && go mod verify

COPY . .

RUN go build -o server ./cmd/server


CMD ["./server"]