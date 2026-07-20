FROM golang:1.24-alpine AS build
WORKDIR /src
COPY go.mod ./
COPY cmd ./cmd
RUN go test ./... && CGO_ENABLED=0 go build -trimpath -ldflags='-s -w' -o /docker-engine-gateway ./cmd/gateway

FROM gcr.io/distroless/static-debian12
COPY --from=build /docker-engine-gateway /docker-engine-gateway
EXPOSE 8080
ENTRYPOINT ["/docker-engine-gateway"]
