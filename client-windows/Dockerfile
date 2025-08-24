FROM golang:1.20-alpine AS build
WORKDIR /app
COPY . .
RUN go build -o client-windows .

FROM alpine:3.18
COPY --from=build /app/client-windows /client-windows
CMD ["/client-windows"]
