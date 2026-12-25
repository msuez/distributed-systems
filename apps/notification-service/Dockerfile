# Build from the repository root: the service uses shared workspace packages.
FROM node:24-alpine AS dependencies
RUN npm install --global pnpm@12.30.1
WORKDIR /app
COPY package.json pnpm-lock.yaml pnpm-workspace.yaml ./
COPY apps/notification-service/package.json apps/notification-service/
COPY platform/libs/ts/contracts/package.json platform/libs/ts/contracts/
COPY platform/libs/ts/events/package.json platform/libs/ts/events/
COPY platform/libs/ts/messaging/package.json platform/libs/ts/messaging/
COPY platform/libs/ts/rpc/package.json platform/libs/ts/rpc/
COPY platform/libs/ts/telemetry/package.json platform/libs/ts/telemetry/
RUN pnpm install --frozen-lockfile --prod --filter 'notification-service...'

FROM ghcr.io/amacneil/dbmate:2.39.0 AS migrations
COPY apps/notification-service/migrations /migrations
USER 65532
ENTRYPOINT ["dbmate", "--migrations-dir", "/migrations", "--no-dump-schema"]
CMD ["--wait", "up"]

FROM node:24-alpine AS service
WORKDIR /app
COPY --from=dependencies /app ./
COPY platform/libs/ts platform/libs/ts
COPY apps/notification-service apps/notification-service
USER 1000
CMD ["node", "apps/notification-service/src/server.ts"]
