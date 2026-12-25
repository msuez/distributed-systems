# Runbook

Commands read the local cluster unless they say otherwise. They assume:

```bash
alias kds='kubectl --context kind-distributed-systems'
```

## Is it healthy?

```bash
kds get applications -n argocd
kds get pods -A
make check-policies
make test-e2e-cluster
```

`check-policies` tries allowed and forbidden connections. `test-e2e-cluster` signs up, signs in and changes a
password in a real browser, and leaves its users behind.

## Follow one request

1. Open <http://jaeger.localhost:8090>, choose the service `webapp` or `api-gateway` and find the trace. A
   sign-up goes from the browser's request to the welcome email.
2. Search the logs for its trace id:

```bash
kds logs -n apps -l app.kubernetes.io/part-of=distributed-systems -c logger-sidecar --tail=-1 | grep <trace id>
```

Metrics have no dashboard. Read them with a port-forward, then at <http://localhost:8889/metrics>:

```bash
kds port-forward -n observability deploy/otel-collector 8889
```

## Symptoms

| Symptom                                                               | Look at                                                                                                                                                                |
| --------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Sign-ups stay pending                                                 | `ds_outbox_depth` and `ds_outbox_age_seconds`; then RabbitMQ and notification-service. After 60 s a sign-up is rejected and its email is free again                    |
| No welcome email                                                      | The same metrics for `event_outbox`; then Kafka. Emails are in the output of notification-service                                                                      |
| The API answers 503                                                   | `ds_circuit_state` (2 is open); then auth-service and PostgreSQL                                                                                                       |
| The API answers 429                                                   | A client limit in api-gateway, or without a JSON body the ingress limit. 408 and 413 come from the ingress too: a request took over 10 s to arrive, or has over 64 KiB |
| 403 `RBAC: access denied`, 503 `upstream connect error`, or a timeout | A connection that nobody declared: `callers` and `dependencies` in `platform/values/local`                                                                             |
| Pods cannot read secrets                                              | The AWS emulator lost its state: `make cloud`, then `make aws-access`                                                                                                  |

Messages that failed every retry wait in a `.dead` queue for 7 days. Nothing alerts on them:

```bash
kds exec -n data rabbitmq-0 -- rabbitmqctl -q list_queues name messages
```

The log line `command moved to the dead queue` or `message failed for the last time` says why.

Events have a Kafka topic instead, `identity.user.registered.v1.<consumer group>.dead`, and the log line
`event moved to the dead topic`.

## Practice failures

```bash
make drills
```

It stops RabbitMQ, Kafka, MySQL, Redis and PostgreSQL in turn and kills processes at random, and checks that
every sign-up still ends with an active user and an email. It takes about two minutes and does not touch the cluster.

## Send telemetry to Datadog

Delivery has only been tested against a fake server.

1. Set `datadog: true` in `platform/charts/service/values.yaml` and `platform/observability/values.yaml`, and
   commit. This opens port 443 to the internet.
2. Create the Secrets. The key is read from the keyboard and stays out of the shell history. Use the site of
   your account:

```bash
read -rs DD_API_KEY
```

```bash
printf %s "$DD_API_KEY" | kds create secret generic datadog -n observability --from-file=DD_API_KEY=/dev/stdin --from-literal=DD_SITE=datadoghq.com
```

```bash
printf %s "$DD_API_KEY" | kds create secret generic datadog -n apps --from-file=DD_API_KEY=/dev/stdin --from-literal=DD_LOGS_ENDPOINT=https://otlp.datadoghq.com/v1/logs
```

```bash
unset DD_API_KEY
```

3. Run `make release`, and then restart what reads the Secrets:

```bash
kds rollout restart deployment -n observability otel-collector
```

```bash
kds rollout restart deployment -n apps
```
