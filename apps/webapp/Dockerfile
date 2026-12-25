# Build from the repository root: the app is part of the pnpm workspace.
FROM node:24-alpine AS build
RUN npm install --global pnpm@12.30.1
WORKDIR /app
ENV NEXT_TELEMETRY_DISABLED=1
COPY package.json pnpm-lock.yaml pnpm-workspace.yaml ./
COPY apps/webapp/package.json apps/webapp/
COPY platform/libs/ts/telemetry/package.json platform/libs/ts/telemetry/
RUN pnpm install --frozen-lockfile --filter 'webapp...'
COPY platform/libs/ts/telemetry platform/libs/ts/telemetry
COPY apps/webapp apps/webapp
# The browser tests reach into the gateway's sources, and the build would type-check them.
RUN rm -rf apps/webapp/e2e
RUN pnpm --filter webapp build

FROM node:24-alpine AS service
WORKDIR /app
ENV NODE_ENV=production NEXT_TELEMETRY_DISABLED=1 PORT=3000 HOSTNAME=0.0.0.0
# The standalone output mirrors the repository layout and omits the static assets.
COPY --from=build /app/apps/webapp/.next/standalone ./
COPY --from=build /app/apps/webapp/.next/static apps/webapp/.next/static
USER 1000
CMD ["node", "apps/webapp/server.js"]
