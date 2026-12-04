FROM golang:1.26-alpine
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY main.go .
RUN go build -o orders-api .
ENV DB_PATH=/data/orders.db
EXPOSE 8002
CMD ["./orders-api"]
