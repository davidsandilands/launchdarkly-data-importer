FROM golang:1.27 AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
ARG VERSION=dev
RUN CGO_ENABLED=0 go build -trimpath -ldflags "-s -w -X main.version=${VERSION}" -o /ld-pack-exporter ./cmd/ld-pack-exporter

ARG PACKS=usage
FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /ld-pack-exporter /ld-pack-exporter
ARG PACKS
ENV PACKS=${PACKS}
LABEL org.opencontainers.image.title="ld-pack-exporter" \
      org.opencontainers.image.description="LaunchDarkly data packs as Prometheus metrics. Run with the docs argument to print the metric catalog." \
      io.launchdarkly.packs="${PACKS}"
EXPOSE 9712
USER nonroot
ENTRYPOINT ["/ld-pack-exporter"]
