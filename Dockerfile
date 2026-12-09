FROM golang:1.27 AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
ARG VERSION=dev
RUN CGO_ENABLED=0 go build -trimpath -ldflags "-s -w -X main.version=${VERSION}" -o /ld-pack-exporter ./cmd/ld-pack-exporter

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /ld-pack-exporter /ld-pack-exporter
EXPOSE 9712
USER nonroot
ENTRYPOINT ["/ld-pack-exporter"]
