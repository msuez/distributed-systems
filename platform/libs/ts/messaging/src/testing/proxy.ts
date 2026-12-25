import { type AddressInfo, connect, createServer, type Socket } from 'node:net';

/** A TCP tunnel to a server that a test can cut, or make go silent. */
export async function proxyTo(target: string) {
  const { hostname, port } = new URL(target);
  const sockets = new Set<Socket>();
  const links = new Set<{ silent: boolean }>();
  let down = false;
  let silent = false;
  let swallowed = 0;

  function track(socket: Socket, closed: () => void) {
    sockets.add(socket);
    socket.on('error', () => {});
    socket.on('close', () => {
      sockets.delete(socket);
      closed();
    });
  }

  // Half-open: a silent tunnel must not even answer the FIN of its client.
  const server = createServer({ allowHalfOpen: true }, (client) => {
    if (down) {
      client.destroy();
      return;
    }
    const link = { silent };
    links.add(link);
    const upstream = silent ? undefined : connect(Number(port), hostname);
    const forward = (from: Socket, to: Socket | undefined) => {
      from.on('data', (chunk) => {
        if (link.silent) swallowed++;
        else to?.write(chunk);
      });
      from.on('end', () => {
        if (!link.silent) to?.end();
      });
    };
    forward(client, upstream);
    track(client, () => upstream?.destroy());
    if (upstream) {
      forward(upstream, client);
      track(upstream, () => {
        if (!link.silent) client.destroy();
      });
    }
  });
  await new Promise<void>((resolve) => server.listen(0, '127.0.0.1', resolve));
  const tunneled = new URL(target);
  tunneled.hostname = '127.0.0.1';
  tunneled.port = String((server.address() as AddressInfo).port);

  const drop = () => {
    for (const socket of sockets) socket.destroy();
  };
  /** Drops every connection and refuses new ones for a while. */
  const cut = async (ms = 200) => {
    down = true;
    drop();
    await new Promise((resolve) => setTimeout(resolve, ms));
    down = false;
  };
  /** Open and new connections stay open and carry nothing, until `speak`. */
  const goSilent = () => {
    silent = true;
    for (const link of links) link.silent = true;
  };
  /** New connections work again. The silenced ones stay silent for good. */
  const speak = () => {
    silent = false;
  };
  const close = () =>
    new Promise<void>((resolve) => {
      drop();
      server.close(() => resolve());
    });
  return { url: tunneled.href, cut, goSilent, speak, swallowed: () => swallowed, close };
}
