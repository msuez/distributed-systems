// The emulated email only exists in the notification service's output.
import { execFileSync } from 'node:child_process';

const kubectl = ['--context', 'kind-distributed-systems', '-n', 'apps'];
const selector = 'app.kubernetes.io/name=notification-service';

/** What the emails to the person called `name` say. Only their name identifies them there. */
export function emailsTo(name: string): string[] {
  const logs = ['logs', '-l', selector, '-c', 'notification-service', '--since=2m', '--tail=-1'];
  return execFileSync('kubectl', [...kubectl, ...logs], { encoding: 'utf8' })
    .split('\n')
    .filter((line) => line.includes('"smtp-emulator"') && line.includes(`Hello ${name},`))
    .map((line) => (JSON.parse(line) as { text: string }).text);
}
