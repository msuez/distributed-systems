# distributed-systems

A distributed system that runs entirely on a laptop: web app, API gateway and backend services
that talk over gRPC, RabbitMQ and Kafka, on Kubernetes with GitOps, a service mesh and an
emulated AWS.

## Start

```bash
make tools
make install
make test-integration
```

Run `make help` for every target. Read [CLAUDE.md](CLAUDE.md) for the layout and rules, and
[docs/adr](docs/adr) for the decisions behind them.
