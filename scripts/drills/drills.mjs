import { setTimeout as sleep } from 'node:timers/promises';
import {
  active,
  call,
  docker,
  kill,
  password,
  services,
  signUp,
  start,
  until,
  waiting,
  welcomed,
} from './system.mjs';

let failed = false;
const report = (label, pass, detail = '') => {
  failed ||= !pass;
  process.stdout.write(`${pass ? 'ok   ' : 'FAIL '} ${label} ${detail}\n`);
};
const everyone = async (people, check) =>
  (await Promise.all(people.map(async (person) => (await check(person)) || person.name))).every(
    (result) => result === true,
  );

/** Every sign-up ends with an active user and a welcome email. */
async function settled(label, people) {
  report(
    `${label}: ${people.length} sign-ups accepted`,
    people.every((p) => p.accepted),
  );
  const from = Date.now();
  report(`${label}: all active`, await until(() => everyone(people, active)));
  const seconds = ((Date.now() - from) / 1000).toFixed(1);
  report(`${label}: all welcomed`, await until(() => people.every(welcomed)), `(${seconds} s)`);
}

const many = (n) => Promise.all(Array.from({ length: n }, signUp));

/** Stops a store, runs `meanwhile`, and starts it again. */
async function outage(store, meanwhile) {
  docker('stop', '-t', '5', `drill-${store}`);
  try {
    return await meanwhile();
  } finally {
    docker('start', `drill-${store}`);
  }
}

services.forEach(start);
const ready = await until(async () => {
  const answers = await Promise.all([call('GET', '/users'), call('GET', '/users')]);
  return answers.every(({ status }) => status === 200);
});
report('the system starts', ready);
const [first, ...others] = await many(6);
await settled('no failure', [first, ...others]);

for (const store of ['rabbitmq', 'kafka', 'mysql']) {
  const people = await outage(store, async () => {
    const accepted = await many(8);
    await sleep(5000);
    // Otherwise the store was not really down, and the rest would prove nothing.
    report(`${store} down: nobody is welcomed yet`, !accepted.some(welcomed));
    return accepted;
  });
  await settled(`${store} down`, people);
}

await outage('redis', async () => {
  const reads = await Promise.all(Array.from({ length: 10 }, () => call('GET', '/users')));
  const slowest = Math.round(Math.max(...reads.map(({ ms }) => ms)));
  report(
    'redis down: the directory answers',
    reads.every((r) => r.status === 200),
    `(${slowest} ms)`,
  );
  const signin = { body: { email: first.email, password } };
  report('redis down: sign-in works', (await call('POST', '/auth/signin', signin)).status === 200);
  await settled('redis down', await many(4));
});

const refused = await outage('postgres', () =>
  Promise.all(Array.from({ length: 10 }, () => call('GET', `/users/${first.id}`))),
);
const slowest = Math.round(Math.max(...refused.map(({ ms }) => ms)));
report(
  'postgres down: refused in time',
  refused.every((r) => r.status === 503 && r.ms < 4000),
  `(${slowest} ms)`,
);
await settled('postgres back', await many(8));

let kills = 0;
let signingUp = true;
const killing = (async () => {
  while (signingUp) {
    const victim = services[Math.floor(Math.random() * services.length)];
    await kill(victim);
    kills++;
    await sleep(100);
    start(victim);
    await sleep(200 + Math.random() * 300);
  }
})();
const survivors = [];
for (let batch = 0; batch < 8; batch++) {
  survivors.push(...(await many(5)));
  await sleep(1000);
}
signingUp = false;
await killing;
await settled(`${kills} processes killed`, survivors);

report('no message is stuck', await until(() => waiting().length === 0, 60), waiting().join(' '));
const codes = await Promise.all(services.map((name) => kill(name, 'SIGTERM')));
report(
  'every process stops cleanly',
  codes.every((code) => code === 0),
  codes.join(' '),
);
process.exit(failed ? 1 : 0);
