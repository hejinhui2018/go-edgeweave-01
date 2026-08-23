FROM golang:1.23.12 AS build
WORKDIR /src
COPY . .
RUN go build -o /out/edgeweave-server ./cmd/edgeweave-server

FROM gcr.io/distroless/static-debian12
COPY --from=build /out/edgeweave-server /edgeweave-server
ENTRYPOINT ["/edgeweave-server"]
