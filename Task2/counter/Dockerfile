FROM golang:1.26-alpine AS build
RUN apk add --no-cache gcc musl-dev
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY main.go .
RUN go build -o /counter .

FROM alpine:3.23
COPY --from=build /counter /usr/local/bin/counter
RUN mkdir /data && chown nobody /data
WORKDIR /data
USER nobody
CMD ["counter"]
