# Build the Go binary for the target platform, cross-compiling on the build host
FROM --platform=$BUILDPLATFORM golang:1.26 AS builder
ARG TARGETOS TARGETARCH TARGETVARIANT
WORKDIR /app
COPY go.mod main.go ./
RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH GOARM=${TARGETVARIANT#v} \
    go build -trimpath -ldflags="-s -w" -o cpu-load-server .

# A minimal image with just the static binary, running as a non-root user
FROM scratch
COPY --from=builder /app/cpu-load-server /cpu-load-server
USER 65532:65532
EXPOSE 8080
ENTRYPOINT ["/cpu-load-server"]
