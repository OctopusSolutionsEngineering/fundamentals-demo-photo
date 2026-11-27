# Build stage runs on the runner's own architecture and cross-compiles,
# so a multi-architecture image needs no emulation.
FROM --platform=$BUILDPLATFORM golang:1.21-alpine AS builder
ARG TARGETOS
ARG TARGETARCH
WORKDIR /build
COPY go.mod ./
COPY cmd ./cmd
RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH \
    go build -trimpath -ldflags "-s -w" -o server ./cmd/server

FROM gcr.io/distroless/static-debian12:nonroot
ARG VERSION=dev
ARG IMAGE=unknown
ENV APP_VERSION=${VERSION} \
    APP_IMAGE=${IMAGE} \
    PORT=8080
WORKDIR /app
COPY --from=builder /build/server /app/server
EXPOSE 8080
USER 1000:1000
ENTRYPOINT ["/app/server"]
