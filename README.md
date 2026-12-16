# OFM Payment Service

Owns payment intents, webhook state, Connect accounts, releases, transfers and refunds. Public webhook HTTP belongs to gateway; this service exposes gRPC commands.

## Ownership and flow

Gateway webhook HTTP → payment gRPC; saga workflow; PostgreSQL/Redis; Stripe real mode.

## Technologies and libraries

Go, Stripe Go SDK v85, gRPC, pgx/sqlx, Redis, Kafka/NATS, OTel, Fx.

| Library | Role |
|---|---|
| `pgx/v5` and `sqlx` | PostgreSQL driver and SQL convenience layer for the service-owned write model. |
| `stripe-go/v85` | Stripe API integration for payment operations. |
| `google.golang.org/grpc` + protobuf | Typed internal RPC APIs and generated wire contracts. |
| `segmentio/kafka-go` | Kafka consumer/producer integration for event, CDC, or recovery flows. |
| `nats.go` | NATS connection and JetStream command/event transport. |
| `go-redis/v9` | Redis client for derived read models, coordination, or session state. |
| `go.uber.org/zap` / `ofm-common/pkg/logging` | Structured JSON application logs. |
| `prometheus/client_golang` / shared metrics | Counters, histograms and `/metrics` exposition. |
| OpenTelemetry SDK + OTLP | Distributed trace creation/export; HTTP/gRPC instrumentation where the service has those boundaries. |
| `go.uber.org/fx` | Explicit dependency composition and lifecycle wiring. |

## Local fake Stripe mode

Set `STRIPE_FAKE_ENABLED=true` for deterministic local experiments. The fake adapter skips calls to Stripe but still exercises the payment state machine, persistence, idempotency and downstream event flow. In normal mode, configure Stripe credentials and let API Gateway receive and verify provider webhooks before forwarding commands over gRPC.

## Environment variables

| Variable | Required / default | Purpose |
|---|---|---|
| `APP_ENV` | Optional; default is configured in code | Selects the runtime environment. |
| `APP_LOG_LEVEL` | Optional; default is configured in code | Sets the minimum application log level. |
| `APP_NAME` | Optional; default is configured in code | Sets the service name used in startup and telemetry. |
| `APP_OBSERVABILITY_MODE` | Optional; default is configured in code | Selects production or development transport log detail. |
| `DB_CONN_MAX_LIFETIME` | Optional; default is configured in code | Maximum lifetime for pooled database connections. |
| `DB_HOST` | Required | PostgreSQL hostname. |
| `DB_MAX_IDLE_CONNS` | Optional; default is configured in code | Maximum idle database connections. |
| `DB_MAX_OPEN_CONNS` | Optional; default is configured in code | Maximum database connection pool size. |
| `DB_NAME` | Required | Database name. |
| `DB_PASSWORD` | Required | Secret or credential. Supply through a local secret or deployment secret; do not commit real values. |
| `DB_PORT` | Required | PostgreSQL port. |
| `DB_SSLMODE` | Optional; default is configured in code | PostgreSQL TLS mode. |
| `DB_USER` | Required | Database username. |
| `GRPC_HOST` | Optional; default is configured in code | Internal gRPC listener address. |
| `GRPC_PORT` | Optional; default is configured in code | Internal gRPC listener address. |
| `KAFKA_PAYMENT_GROUP_ID` | Optional; default is configured in code | Kafka consumer group or durable identity. |
| `KAFKA_PAYMENT_INDEXED_TOPIC` | Optional; default is configured in code | Kafka topic used for this event or command boundary. |
| `KAFKA_PAYMENT_INTENT_TOPIC` | Optional; default is configured in code | Kafka topic used for this event or command boundary. |
| `KAFKA_PAYMENT_PROJECTION_TOPIC` | Optional; default is configured in code | Kafka topic used for this event or command boundary. |
| `KAFKA_PAYMENT_RECOVERY_COMPLETED_TOPIC` | Optional; default is configured in code | Kafka topic used for this event or command boundary. |
| `KAFKA_PAYMENT_RECOVERY_GROUP` | Optional; default is configured in code | Kafka consumer group or durable identity. |
| `KAFKA_PAYMENT_RECOVERY_TOPIC` | Optional; default is configured in code | Kafka topic used for this event or command boundary. |
| `METRICS_ENABLED` | Optional; default is configured in code | Enables or disables the Prometheus endpoint. |
| `METRICS_HOST` | Optional; default is configured in code | Prometheus listener host. |
| `METRICS_PATH` | Optional; default is configured in code | Prometheus scrape path. |
| `METRICS_PORT` | Optional; default is configured in code | Prometheus listener port. |
| `MIGRATIONS_PATH` | Optional; default is configured in code | Database migration path or schema tracking configuration. |
| `MIGRATIONS_TABLE` | Optional; default is configured in code | Database migration path or schema tracking configuration. |
| `OTEL_EXPORTER_OTLP_ENDPOINT` | Optional; default is configured in code | OpenTelemetry exporter endpoint or protocol. |
| `OTEL_EXPORTER_OTLP_PROTOCOL` | Optional; default is configured in code | OpenTelemetry exporter endpoint or protocol. |
| `REDIS_DB` | Optional; default is configured in code | Redis connection, pool or derived read-model configuration. |
| `REDIS_HOST` | Required | Redis connection, pool or derived read-model configuration. |
| `REDIS_PASSWORD` | Optional; unset unless needed | Secret or credential. Supply through a local secret or deployment secret; do not commit real values. |
| `REDIS_PORT` | Required | Redis connection, pool or derived read-model configuration. |
| `SERVICE_VERSION` | Optional; default is configured in code | Version attached to telemetry resource attributes. |
| `STRIPE_CONNECT_COUNTRY` | Optional; default is configured in code | Stripe API, webhook, or Connect configuration. |
| `STRIPE_CONNECT_REFRESH_URL` | Required | Stripe API, webhook, or Connect configuration. |
| `STRIPE_CONNECT_RETURN_URL` | Required | Stripe API, webhook, or Connect configuration. |
| `STRIPE_FAKE_ENABLED` | Optional; default is configured in code | Stripe API, webhook, or Connect configuration. |
| `STRIPE_SECRET_KEY` | Required | Secret or credential. Supply through a local secret or deployment secret; do not commit real values. |
| `TRACING_ENABLED` | Optional; default is configured in code | Enables OpenTelemetry trace export. |
| `TRACING_SAMPLE_RATIO` | Optional; default is configured in code | Fraction of traces sampled. |

The table follows the runtime configuration in `config/` (or `internal/config/`). See [`.env.example`](.env.example) for a local template. Never commit real credentials.

## Observability

Services use Uber `zap` structured JSON logs, Prometheus metrics and OpenTelemetry traces. Logs flow through Vector to ClickHouse/Grafana; Prometheus scrapes metrics; OTLP traces flow through the Collector to Tempo/Grafana. See observability configuration in [ofm-infra](https://github.com/ofm-microservices/ofm-infra).

## Tests

`go test ./...` runs the focused standard-library unit tests for payment logic/adapters. No Ginkgo, GoMock, or Testcontainers dependency is declared.

## Local development

```sh
cp .env.example .env
go test ./...
go run ./cmd/payment-service
```

To start the complete local stack, open [ofm-infra](https://github.com/ofm-microservices/ofm-infra) and run `just up`. The service Dockerfile and Helm values are deployment sources.

## Related references

- Shared contracts: [ofm-common](https://github.com/ofm-microservices/ofm-common)
- Local infrastructure: [ofm-infra](https://github.com/ofm-microservices/ofm-infra)
