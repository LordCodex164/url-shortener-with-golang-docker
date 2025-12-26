FROM golang:tip-alpine3.23

WORKDIR /build

COPY go.mod .

COPY go.sum .

COPY . .

RUN go build -o bin/url-shortener 

EXPOSE 8000

ENTRYPOINT [ "bin/url-shortener" ]