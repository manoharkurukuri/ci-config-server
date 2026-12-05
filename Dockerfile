FROM golang:1.27-bookworm AS build
WORKDIR /src
COPY go.mod ./
COPY . .
# Generates go.sum on first build; commit it after running go mod tidy locally.
RUN go mod tidy && go test ./... && CGO_ENABLED=0 go build -trimpath -o /out/ci-config-server .

FROM alpine:3.22
RUN addgroup -S app && adduser -S -G app app
COPY --from=build /out/ci-config-server /usr/local/bin/ci-config-server
COPY libsonnets/ /libsonnets/
USER app
EXPOSE 8080
ENTRYPOINT ["/usr/local/bin/ci-config-server"]
