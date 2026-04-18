# Build
FROM golang:1.22-alpine AS build
WORKDIR /src
COPY go.mod ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/kitekvd ./cmd/kitekvd

FROM alpine:3.19
RUN adduser -D -H -s /sbin/nologin kitekv
USER kitekv
WORKDIR /home/kitekv
COPY --from=build /out/kitekvd /usr/local/bin/kitekvd
EXPOSE 6379 2112
ENV KITEKV_ADDR=:6379
ENTRYPOINT ["/usr/local/bin/kitekvd"]
