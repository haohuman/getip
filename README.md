# getip

A simple Go service to return the client's IP address.

## Build

```sh
go build -o getip
```

## Run

```sh
./getip
```

## What IPs can be obtained

This service prints the following values when you access `/`:

- `remote addr`: the socket address of the client connection as seen by the Go server. This is usually the direct IP and port of the requester.
- `X-REAL-IP`: value of the `X-REAL-IP` request header.
- `X-FORWARDED-FOR`: value of the `X-FORWARDED-FOR` request header.
- `X-ORIGINAL-FORWARDED-FOR`: value of the `X-ORIGINAL-FORWARDED-FOR` request header.
- `X-Real-IP`: value of the `X-Real-IP` request header.
- `X-Forwarded-For`: value of the `X-Forwarded-For` request header.

The service also prints all request headers and lists all `X-Forwarded-For` header values.

Note: the returned IPs depend on your network and proxy configuration. If a reverse proxy or load balancer sets forwarding headers, those values may differ from the raw `remote addr`.

## Docker

```sh
docker build -t getip .
docker run -p 8080:8080 getip
```

## License

MIT
