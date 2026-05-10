FROM golang:1.23.1-alpine3.20 AS builder

ENV GOPROXY=https://goproxy.cn,direct
ENV GO111MODULE=on
ENV CGO_ENABLED=1

RUN sed -i 's/dl-cdn.alpinelinux.org/mirrors.ustc.edu.cn/g' /etc/apk/repositories

RUN rm -rf ~/.cache/go-build

# 安装依赖
RUN apk update --no-cache && apk add pkgconf gcc libc-dev musl-dev

WORKDIR  /app

COPY go.mod go.sum ./

RUN go mod download

COPY .  .

# RUN go build -tags musl -installsuffix cgo -ldflags '-extldflags "-static"' -o server .
RUN go build -tags musl -o server .

FROM alpine:3.20

WORKDIR /root/

COPY --from=builder /app/server .

CMD [ "./server" ]