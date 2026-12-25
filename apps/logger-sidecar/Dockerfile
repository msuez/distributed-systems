# Build from the repository root: the sidecar uses shared libraries.
FROM golang:1.27.5-alpine AS build
WORKDIR /src
COPY platform/libs/go/go.mod platform/libs/go/go.sum platform/libs/go/
COPY apps/logger-sidecar/go.mod apps/logger-sidecar/go.sum apps/logger-sidecar/
RUN cd apps/logger-sidecar && go mod download
COPY platform/libs/go platform/libs/go
COPY apps/logger-sidecar apps/logger-sidecar
RUN cd apps/logger-sidecar && CGO_ENABLED=0 go build -trimpath -ldflags='-s -w' -o /out/logger-sidecar ./cmd/logger-sidecar

FROM gcr.io/distroless/static-debian13:nonroot AS service
COPY --from=build /out/logger-sidecar /logger-sidecar
USER 65532
ENTRYPOINT ["/logger-sidecar"]
