FROM golang:1.23-alpine AS build
WORKDIR /src
COPY go.mod ./
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -o /out/ikev2-control-plane ./cmd/server
FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/ikev2-control-plane /ikev2-control-plane
COPY configs/config.yaml /configs/config.yaml
EXPOSE 18335/udp 4500/udp 19035
ENTRYPOINT ["/ikev2-control-plane", "-config", "/configs/config.yaml"]

