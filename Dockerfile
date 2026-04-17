FROM golang:1.22-alpine AS builder
WORKDIR /app
COPY go.mod ./
RUN go mod download
COPY . .
RUN go build -o /notifications .

FROM alpine:3.19
COPY --from=builder /notifications /notifications
EXPOSE 3002
CMD ["/notifications"]
