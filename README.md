# distributed-systems

A distributed system that runs entirely on a laptop: web app, API gateway and backend services
that talk over gRPC, RabbitMQ and Kafka, on Kubernetes with GitOps, a service mesh and an
emulated AWS.

## Start

```bash
make tools
make install
make test-integration
make dev
```

`make dev` starts the data stores (PostgreSQL, Redis, RabbitMQ, MySQL and Kafka), applies the
migrations and runs the auth and notification services,
the API gateway (<http://localhost:8088>) and the web app (<http://localhost:3000>) on this machine.
No real email leaves the machine: the notification service prints each one to its output.
Each run creates a new token signing key, so you sign in again after a restart.

## Run it on Kubernetes

Docker needs 16 GB of memory.

```bash
make cloud
make cluster
```

`make cloud` starts the AWS emulator and creates its secrets; `make cluster` creates the kind cluster,
Gitea and Argo CD, and deploys the services. The web app is then at <http://app.localhost:8090> and the
API at <http://api.localhost:8090/docs>.

- Ship a committed change: `make release`. If it needs a new secret, run `make cloud` and
  `make aws-access` first; the cluster picks the secret up within 5 minutes.
- After running `make cloud` again: `make aws-access`.
- Remove the cluster and its data: `make cluster-down`.

Run `make help` for every target. Read [CLAUDE.md](CLAUDE.md) for the layout and rules, and
[docs/adr](docs/adr) for the decisions behind them.
