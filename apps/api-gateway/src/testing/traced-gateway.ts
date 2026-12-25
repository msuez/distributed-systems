// The real gateway process in front of an in-memory auth-service, for the web app's tests.
import { startFakeAuth } from './fake-auth.ts';

const auth = await startFakeAuth();
process.env.AUTH_SERVICE_URL = auth.url;
process.env.AUTH_JWKS_URL = auth.jwksUrl;
await import('../server.ts');
