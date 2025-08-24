FROM golang:1.20-alpine AS build
WORKDIR /app
COPY . .
RUN go build -o log-server .

FROM alpine:3.18
WORKDIR /
COPY --from=build /app/log-server /log-server
COPY --from=build /app/routes /routes
COPY --from=build /app/services /services
CMD ["/log-server"]
