FROM golang:1.20-alpine AS build
WORKDIR /app
COPY . .
RUN go build -o log-collector .

FROM alpine:3.18
COPY --from=build /app/log-collector /log-collector
CMD ["/log-collector"]
