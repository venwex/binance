FROM golang:1.26.8 AS build

WORKDIR /src
COPY . .

ARG SERVICE
RUN CGO_ENABLED=0 go build -o /server ./cmd/${SERVICE}

FROM alpine:3.22
RUN apk add --no-cache ca-certificates
COPY --from=build /server /server
CMD ["/server"]

FROM alpine:3.22
RUN apk add --no-cache ca-certificates

WORKDIR /app
COPY --from=build /server /server
COPY --from=build /src/internal/services/binance_credentials/mini-app /app/mini-app

CMD ["/server"]