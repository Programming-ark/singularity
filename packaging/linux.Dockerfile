FROM golang:1.25-bookworm AS builder
RUN dpkg --add-architecture arm64 && apt-get update && apt-get install -y --no-install-recommends gcc-aarch64-linux-gnu libc6-dev-arm64-cross libgl1-mesa-dev xorg-dev libgl-dev:arm64 libxcursor-dev:arm64 libxrandr-dev:arm64 libxinerama-dev:arm64 libxi-dev:arm64 libxxf86vm-dev:arm64 libxext-dev:arm64 libx11-dev:arm64
WORKDIR /src
COPY . .
ARG ARCH
ARG FLAGS
RUN --mount=type=cache,target=/root/.cache/go-build \
    if [ "$ARCH" = arm64 ]; then export CC=aarch64-linux-gnu-gcc PKG_CONFIG_LIBDIR=/usr/lib/aarch64-linux-gnu/pkgconfig:/usr/share/pkgconfig; fi && \
    GOARCH="$ARCH" CGO_ENABLED=1 go build -mod=vendor -tags x11 -trimpath -buildvcs=false -ldflags "$FLAGS" -o /output/SingularitySetup .
FROM scratch
COPY --from=builder /output/ /
