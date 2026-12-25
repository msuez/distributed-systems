# Build from the repository root: the service uses shared workspace packages.
FROM node:24-alpine AS dependencies
RUN npm install --global pnpm@12.30.1
WORKDIR /app
COPY package.json pnpm-lock.yaml pnpm-workspace.yaml ./
COPY apps/api-gateway/package.json apps/api-gateway/
COPY platform/libs/ts/contracts/package.json platform/libs/ts/contracts/
COPY platform/libs/ts/rpc/package.json platform/libs/ts/rpc/
COPY platform/libs/ts/telemetry/package.json platform/libs/ts/telemetry/
RUN pnpm install --frozen-lockfile --prod --filter 'api-gateway...'

FROM node:24-alpine AS service
WORKDIR /app
COPY --from=dependencies /app ./
COPY platform/contracts/openapi platform/contracts/openapi
COPY platform/libs/ts platform/libs/ts
COPY apps/api-gateway apps/api-gateway
USER 1000
CMD ["node", "apps/api-gateway/src/server.ts"]
