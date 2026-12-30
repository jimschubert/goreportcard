FROM golang:1.27-alpine

RUN apk add --update --no-cache git make build-base

COPY . $GOPATH/src/github.com/jimschubert/goreportcard

WORKDIR $GOPATH/src/github.com/jimschubert/goreportcard

RUN make install

EXPOSE 8000

CMD ["make", "start"]
