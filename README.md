# Prometheus Exporter Operator

<img src="img/prometheus-exporter-operator-logo.svg" height="150px" alt="Prometheus Exporter Operator"></img>

[![test](https://github.com/3scale-sre/prometheus-exporter-operator/actions/workflows/test.yaml/badge.svg)](https://github.com/3scale-sre/prometheus-exporter-operator/actions/workflows/test.yaml)
[![alpha-release](https://github.com/3scale-sre/prometheus-exporter-operator/actions/workflows/alpha-release.yaml/badge.svg)](https://github.com/3scale-sre/prometheus-exporter-operator/actions/workflows/alpha-release.yaml)
[![release](https://badgen.net/github/release/3scale-sre/prometheus-exporter-operator)](https://github.com/3scale-sre/prometheus-exporter-operator/releases)
[![license](https://badgen.net/github/license/3scale-sre/prometheus-exporter-operator)](https://github.com/3scale-sre/prometheus-exporter-operator/blob/main/LICENSE)

A Kubernetes Operator built on controller-runtime and [basereconciler](https://github.com/3scale-sre/basereconciler) that centralizes the setup of 3rd party prometheus exporters on **Kubernetes/OpenShift**, with a collection of grafana dashboards.

By just providing a few parameters like _dbHost_ or _dbPort_ — the operator manages the container image, port, arguments, volumes, and the prometheus `ServiceMonitor` and `GrafanaDashboard` objects — you can set up different prometheus exporters to monitor:

- The **internals from different databases**
- **HTTP/TCP endpoints** (availability, latency, SSL/TLS certificate expiration...)
- Any available **cloudwatch metric from any AWS Service**
- Sendgrid email statistics (delivered, bounces, errors, spam...)

The prometheus exporter `type`s currently supported:

- memcached
- redis
- mysql
- postgresql
- sphinx
- manticore
- es (elasticsearch)
- cloudwatch
- probe (blackbox)
- sendgrid

The operator manages the lifecycle of the following objects:

- Deployment (one per CR)
- Service (one per CR)
- ServiceMonitor (optional, one per CR)
- GrafanaDashboard (optional, one per Namespace)

> **NOTE**<br /> Some exporters need **extra objects created beforehand** in order to work, and the names of those objects have to be set on the CR fields that reference them. They are **Secrets (credentials)** or **ConfigMaps (configuration files)** in a specific format; examples for every exporter type are provided in the [examples](examples/) directory.
> <br /> ><br /> **If you modify the content of these extra needed objects (_Secrets_/_Configmaps_), exporters won't load them automatically, so you need to force a new pod creation by for example deleting the running pod.**

## Current status

Operator is available at [OperatorHub.io](https://operatorhub.io/operator/prometheus-exporter-operator) (on both Kubernetes/OpenShift OLM catalogs)

## Requirements

- [prometheus-operator](https://github.com/prometheus-operator/prometheus-operator) serving `monitoring.coreos.com/v1` `ServiceMonitor` (optional, for the `ServiceMonitor` object)
- [grafana-operator](https://github.com/grafana/grafana-operator), v4 (`integreatly.org/v1alpha1`) or v5 (`grafana.integreatly.org/v1beta1`) (optional, for the `GrafanaDashboard` object)

The supplied deployment manifests and OLM bundle include the operator's own
metrics ServiceMonitor and require its CRD. The optional integration above refers
to exporter-owned resources, which are skipped when the corresponding API is
unavailable. See [installation prerequisites](docs/install.md).

## Documentation

- [PrometheusExporter Custom Resource Reference](docs/prometheus-exporter-crd-reference.md)
- [Install](docs/install.md)
- [Development](docs/development.md)
- [Examples](examples/)
- [Release](docs/release.md)

## GrafanaDashboards

`GrafanaDashboards` management is included in the operator:

- For each CR, a `GrafanaDashboard` (optional, enabled by default `grafanaDashboard.enabled: true`) is created, but actually operator manages a single dashboard type per Namespace (not per CR)
- If you deploy several redis CRs and you want the redis dashboard, enable it on every redis CR with the same grafana-operator label selector. The operator manages a single dashboard per Namespace, shared across all CRs of that type.
- Dashboards are namespaced objects named `prometheus-exporter-<type>`, shared by exporters of that type within each namespace.
- All grafana dashboards are preconfigured to use `CR_NAME` as the filter of all possible dashboards of every type (for example `staging-system-memcached`)
- _In the future, `GrafanaDashboard` management may get its own CRD separate from `PrometheusExporter`, so you could have N exporter CRs plus an additional single dashboard CR per exporter type._

### Memcached example dashboard

<img src="img/example-memcached-dashboard.png" height="250px" alt="Example Memcached Dashboard"></img>

### Redis example dashboard

<img src="img/example-redis-dashboard.png" height="250px" alt="Example Redis Dashboard"></img>

### MySQL example dashboard

<img src="img/example-mysql-dashboard.png" height="250px" alt="Example MySQL Dashboard"></img>

### PostgreSQL example dashboard

<img src="img/example-postgresql-dashboard.png" height="250px" alt="Example PostgreSQL Dashboard"></img>

### Sphinx example dashboard

<img src="img/example-sphinx-dashboard.png" height="250px" alt="Example Sphinx Dashboard"></img>

### Manticore example dashboard

<img src="img/example-manticore-dashboard.png" height="250px" alt="Example Manticore Dashboard"></img>

### Elasticsearch example dashboard

<img src="img/example-es-dashboard.png" height="250px" alt="Example Elasticsearch Dashboard"></img>

### AWS CloudWatch example dashboard

<img src="img/example-cloudwatch-dashboard.png" height="250px" alt="Example AWS Cloudwatch Dashboard"></img>

### Blackbox probe example dashboard

<img src="img/example-probe-dashboard.png" height="250px" alt="Example Blackbox Probe Dashboard"></img>

### Sendgrid example dashboard

<img src="img/example-sendgrid-dashboard.png" height="250px" alt="Example Sendgrid Dashboard"></img>

## PrometheusRules

`PrometheusRules` management is NOT included in the operator, because it depends on:

- What you need to monitor (maybe ones just need basic cpu/mem alerts, while others may be interested on specific alerts checking internals of a database)
- Why you want to be paged (severity warning/critical, minutes duration before firing an alert...)
- Customizable thresholds definition (it is something that depends on infrastructure dimensions...)

However, some examples of prometheus rules can be found at [prometheus-rules](prometheus-rules/) directory.

## Contributing

You can contribute by:

- Raising any issues you find using Prometheus Exporter Operator
- Fixing issues by opening [Pull Requests](https://github.com/3scale-sre/prometheus-exporter-operator/pulls)
- Submitting a patch or opening a PR
- Improving documentation
- Talking about Prometheus Exporter Operator

All bugs, tasks or enhancements are tracked as [GitHub issues](https://github.com/3scale-sre/prometheus-exporter-operator/issues).

## License

Prometheus Exporter Operator is under Apache 2.0 license. See the [LICENSE](LICENSE) file for details.
