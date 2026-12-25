# Build from the repository root: the service uses shared libraries.
FROM golang:1.27.3-alpine AS build
WORKDIR /src
COPY platform/libs/go/go.mod platform/libs/go/go.sum platform/libs/go/
COPY apps/auth-service/go.mod apps/auth-service/go.sum apps/auth-service/
RUN cd apps/auth-service && go mod download
COPY platform/libs/go platform/libs/go
COPY apps/auth-service apps/auth-service
RUN cd apps/auth-service && CGO_ENABLED=0 go build -trimpath -ldflags='-s -w' -o /out/auth-service ./cmd/auth-service

FROM ghcr.io/amacneil/dbmate:2.39.0 AS migrations
COPY apps/auth-service/migrations /migrations
USER 65532
ENTRYPOINT ["dbmate", "--migrations-dir", "/migrations", "--no-dump-schema"]
CMD ["--wait", "up"]

FROM gcr.io/distroless/static-debian13:nonroot AS service
COPY --from=build /out/auth-service /auth-service
USER 65532
ENTRYPOINT ["/auth-service"]
