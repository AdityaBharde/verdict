# Verdict

Verdict is a standalone platform for evaluating large language models and regression-testing their behavior.

## Run services

From the repository root, run any service with Go:

```sh
go run ./cmd/gateway
go run ./cmd/api
go run ./cmd/worker
```

Each command starts its corresponding minimal executable entry point.
