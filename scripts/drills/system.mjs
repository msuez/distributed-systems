// Two copies of each service, as in the cluster, and the few calls that the drills make.
import { execFileSync, spawn } from 'node:child_process';
import { openSync, readFileSync } from 'node:fs';
import { setTimeout as sleep } from 'node:timers/promises';

const logs = process.argv[2];
const grpc = (n) => 47_050 + n;
const jwks = (n) => 47_080 + n;
const web = (n) => 47_060 + n;
const specs = {};
for (const n of [1, 2]) {
  specs[`auth-service-${n}`] = [
    `${logs}/auth-service`,
    [],
    { GRPC_ADDR: `127.0.0.1:${grpc(n)}`, HTTP_ADDR: `127.0.0.1:${jwks(n)}` },
  ];
  specs[`api-gateway-${n}`] = [
    'node',
    ['apps/api-gateway/src/server.ts'],
    {
      PORT: String(web(n)),
      AUTH_SERVICE_URL: `http://127.0.0.1:${grpc(n)}`,
      AUTH_JWKS_URL: `http://127.0.0.1:${jwks(n)}/.well-known/jwks.json`,
    },
  ];
  specs[`notification-service-${n}`] = [
    'node',
    ['apps/notification-service/src/server.ts'],
    { PORT: String(47_084 + n) },
  ];
}

const running = {};
export const start = (name) => {
  const [command, args, env] = specs[name];
  const log = openSync(`${logs}/${name}.log`, 'a');
  running[name] = spawn(command, args, {
    env: { ...process.env, ...env },
    stdio: ['ignore', log, log],
  });
};
export const kill = (name, signal = 'SIGKILL') =>
  new Promise((resolve) => {
    const child = running[name];
    if (child.exitCode !== null || child.signalCode) return resolve(child.exitCode);
    child.once('exit', resolve);
    child.kill(signal);
  });
export const services = Object.keys(specs);
for (const signal of ['SIGINT', 'SIGTERM']) process.once(signal, () => process.exit(1));
process.on('exit', () => {
  for (const child of Object.values(running)) child.kill('SIGKILL');
});

export const docker = (...args) =>
  execFileSync('docker', args, { stdio: ['ignore', 'pipe', 'ignore'] }).toString();

export async function until(check, seconds = 90) {
  for (const end = Date.now() + seconds * 1000; Date.now() < end; await sleep(100)) {
    if (await check()) return true;
  }
  return false;
}

let count = 0;
/** One request from a new address, so that the limits per client stay out of the way. */
export async function call(method, path, { body, key } = {}) {
  count++;
  const started = performance.now();
  const response = await fetch(`http://127.0.0.1:${web(1 + (count % 2))}${path}`, {
    method,
    headers: {
      'X-Forwarded-For': `10.${(count >> 16) & 255}.${(count >> 8) & 255}.${count & 255}`,
      ...(body && { 'Content-Type': 'application/json' }),
      ...(key && { 'Idempotency-Key': key }),
    },
    body: body && JSON.stringify(body),
  }).catch(() => undefined);
  const answer = await response?.json().catch(() => undefined);
  return { status: response?.status ?? 0, answer, ms: performance.now() - started };
}

export const password = 'correct-horse-battery';
let people = 0;
/** Repeats one sign-up with the same key until it is accepted, as a person's browser would. */
export async function signUp() {
  const person = { name: `Drill Person ${++people}`, email: `drill-${people}@example.com` };
  const request = { body: { ...person, password }, key: crypto.randomUUID() };
  const slowest = { ms: 0 };
  const accepted = await until(async () => {
    const { status, answer, ms } = await call('POST', '/auth/signup', request);
    slowest.ms = Math.max(slowest.ms, ms);
    person.id = answer?.id;
    return status === 202;
  });
  return { ...person, accepted, slowest: slowest.ms };
}

const emails = () =>
  [1, 2].map((n) => readFileSync(`${logs}/notification-service-${n}.log`, 'utf8')).join('\n');
export const welcomed = ({ name }) => emails().includes(`Hello ${name},`);
export const active = async ({ id }) =>
  (await call('GET', `/users/${id}`)).answer?.status === 'active';

/** Queues that still hold messages, among them those that nobody could process. */
export const waiting = () =>
  docker('exec', 'drill-rabbitmq', 'rabbitmqctl', '-q', 'list_queues', 'name', 'messages')
    .split('\n')
    .filter((line) => /\t[1-9]\d*$/.test(line));
