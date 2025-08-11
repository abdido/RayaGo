FROM golang:1.21-alpine AS build
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /rayago ./cmd/api

FROM alpine:3.18
COPY --from=build /rayago /rayago
EXPOSE 8080
CMD ["/rayago"]
