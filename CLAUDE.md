# distributed-systems

Local-first distributed system: Next.js web app, Express gateway, Go and Node services on
Kubernetes. Everything runs on one machine; AWS is emulated.

## Folder map

| Folder      | Owns                                                                       |
| ----------- | -------------------------------------------------------------------------- |
| `apps/`     | Deployable applications. Each owns its data; none reads another's database |
| `platform/` | Contracts, shared libraries, charts, Argo CD, mesh, observability          |
| `infra/`    | Terraform modules, Terragrunt live config, local cluster and emulator      |
| `docs/adr/` | Architecture decisions                                                     |

## Workflow

One vertical slice per branch. Per slice: contract first, then `swe-core:tdd`, then review with
`swe-core:code-reviewer`. Agents by folder: contracts → `contract-designer`; `apps/*` →
`backend-engineer` or `frontend-engineer`; `infra/` → `infra-engineer`; charts and cluster →
`platform-engineer`; tests → `test-engineer`.

Commits are atomic Conventional Commits; test and implementation land together.

## Rules

- KISS: one responsibility per file, at most 150 lines. Grow in files and folders, not in lines.
- Services talk only through `rpcRequest`, `rpcAsyncRequest` and domain events.
- Layers: `presentation → application → domain`; `infrastructure` implements domain and
  application ports. The domain imports no framework.
- Every state-changing operation is idempotent. Only the immediate caller retries.
- Contract changes are backward compatible. Never edit generated code (`gen/`).
- Never log credentials, tokens or emails. No secrets in git.
- Never run apply, install, sync or delete against a cluster or AWS; the user runs bootstrap.

## Commands

`make help` lists them. Usual loop: `make test`, `make test-integration`, `make lint`.
