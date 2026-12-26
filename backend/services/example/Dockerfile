FROM golang:1.27.5-trixie@sha256:9e90ede802d84ae4c908cea5ebd9751386bd5c925d94e51c45b38844341e4e50 AS build

ENV CGO_ENABLED=0
WORKDIR /build

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN go build -mod=readonly -trimpath -ldflags="-s -w" -o /out/example ./services/example/cmd/example

FROM scratch

COPY --from=build /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/ca-certificates.crt
COPY --from=build /out/example /example

USER 65532:65532
EXPOSE 8080
ENTRYPOINT ["/example"]
