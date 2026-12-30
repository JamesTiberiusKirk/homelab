FROM golang:1.26-alpine AS builder
WORKDIR /build
COPY main.go .
RUN CGO_ENABLED=0 go build -trimpath -o /library-sync main.go

FROM alpine:3.23
RUN apk add --no-cache su-exec
COPY --from=builder /library-sync /usr/local/bin/
# Only the volume root needs initialising. Match the OnScreen uid and NAS group.
ENTRYPOINT ["sh", "-ec", "rm -f /tmp/ready && chown 100:1000 /media && exec su-exec 100:1000 library-sync"]
