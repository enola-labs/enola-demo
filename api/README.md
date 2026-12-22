# Shopfront API

The backend: Go, chi, every route under `/api/v1`.

Part of Shopfront, a demo of [enola](https://github.com/enola-labs/enola) in CI across
several apps. The system, its CI and the scenarios to try are described in the
[README at the root](../README.md).

## Build

```sh
go test ./...
```

## enola

`enola-intent.yaml` declares the layer order the `architecture` job grades this app
against. It also declares the rule the `system` job grades for all four apps:
the admin endpoints in `internal/httpapi/admin.go` are for the web back office, and
the iOS app must not call them.
