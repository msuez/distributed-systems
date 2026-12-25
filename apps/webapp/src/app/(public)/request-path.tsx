import { Globe, KeyRound, Route, Server } from 'lucide-react';

const hops = [
  { icon: Globe, name: 'Your browser', detail: 'Holds only an HTTP-only session cookie' },
  { icon: Server, name: 'Web app', detail: 'Calls the API from the server' },
  { icon: Route, name: 'API gateway', detail: 'Checks the token and limits request rates' },
  { icon: KeyRound, name: 'Auth service', detail: 'Owns accounts and issues tokens' },
];

export function RequestPath() {
  return (
    <section className="rounded-2xl border bg-card p-6" aria-labelledby="request-path">
      <h2 id="request-path" className="mb-5 text-sm font-medium text-muted-foreground">
        How a request travels
      </h2>
      <ol className="grid">
        {hops.map(({ icon: Icon, name, detail }) => (
          <li key={name} className="group relative flex gap-4 pb-6 last:pb-0">
            <span
              className="absolute top-10 bottom-0 left-5 w-px bg-border group-last:hidden"
              aria-hidden
            />
            <span className="grid size-10 shrink-0 place-items-center rounded-xl bg-muted text-primary">
              <Icon className="size-5" aria-hidden />
            </span>
            <div>
              <p className="font-medium">{name}</p>
              <p className="text-sm text-muted-foreground">{detail}</p>
            </div>
          </li>
        ))}
      </ol>
    </section>
  );
}
