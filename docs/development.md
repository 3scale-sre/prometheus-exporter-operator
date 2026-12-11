# Development

The operator is a Go controller built on
[controller-runtime](https://github.com/kubernetes-sigs/controller-runtime) and
[basereconciler](https://github.com/3scale-sre/basereconciler), the same stack
`saas-operator` and `marin3r` use. Everything a PrometheusExporter owns
(Deployment, Service, ServiceMonitor, GrafanaDashboard) is described by the
generators in `internal/pkg/generators/prometheusexporter`; the per-exporter-type
defaults live in `internal/pkg/exporter`.

## Running it locally

To run the operator locally without creating any new image:

* Watching all namespaces (default behaviour):

```bash
make run
```

* Watching a specific namespace using the `WATCH_NAMESPACE` envvar:

```bash
WATCH_NAMESPACE=example make run
```

## Regenerating code and manifests

```bash
make generate              # deepcopy functions
make manifests             # CRD and RBAC from the kubebuilder markers
make bundle VERSION=<x.y.z> [CHANNELS=alpha,stable DEFAULT_CHANNEL=alpha]
make verify-generated      # fails if the generated files are not committed
```

## Tests

```bash
make test       # unit tests + the Ansible parity suite
make test-e2e   # kind cluster, deploys config/testing and runs kuttl
```

`make test` includes `test/parity`, the suite that asserts the generated objects
are identical to the ones the previous Ansible implementation produced. See
[test/parity/README.md](../test/parity/README.md) before touching an expected
manifest there.
