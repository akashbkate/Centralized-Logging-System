FROM golang:1.20-alpine AS build
WORKDIR /app
COPY . .
RUN go build -o client-auth .

FROM alpine:3.18
COPY --from=build /app/client-auth /client-auth
CMD ["/client-auth"]
