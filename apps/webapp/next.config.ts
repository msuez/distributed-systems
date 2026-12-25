import path from 'node:path';
import type { NextConfig } from 'next';

const repoRoot = path.join(import.meta.dirname, '../..');

const securityHeaders = [
  { key: 'X-Content-Type-Options', value: 'nosniff' },
  { key: 'X-Frame-Options', value: 'DENY' },
  { key: 'Content-Security-Policy', value: "frame-ancestors 'none'" },
  { key: 'Referrer-Policy', value: 'no-referrer' },
];

const config: NextConfig = {
  output: 'standalone',
  outputFileTracingRoot: repoRoot,
  // Shared source in TypeScript, which Next has to compile.
  transpilePackages: ['@ds/telemetry'],
  turbopack: { root: repoRoot },
  poweredByHeader: false,
  // Development logs would print action arguments, which include emails.
  logging: {
    serverFunctions: false,
    // The address of this page carries the rescue token.
    incomingRequests: { ignore: [/^\/settings\/password/] },
  },
  agentRules: false,
  // The optimizer caches to disk, and the container filesystem is read-only.
  images: { unoptimized: true },
  headers: async () => [{ source: '/:path*', headers: securityHeaders }],
};

export default config;
