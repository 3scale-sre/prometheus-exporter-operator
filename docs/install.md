# Install

## OperatorHub.io

- **The recommended way to install the operator is to install it via OLM with the version published at [OperatorHub.io](https://operatorhub.io/operator/prometheus-exporter-operator) (on both Kubernetes/OpenShift OLM catalogs)**
- However, there are other options to install it using `kustomize` or `operator-sdk`

## Manual deploy

- The supplied deployment includes the operator's own metrics `ServiceMonitor`,
  so install the `monitoring.coreos.com/v1` ServiceMonitor CRD first. Disabling
  exporter ServiceMonitors in a CR does not remove this installation prerequisite.
- To install without OLM in `prometheus-exporter-operator-system`, select an
  existing [published release](https://github.com/3scale-sre/prometheus-exporter-operator/releases):

```bash
VERSION=0.9.2 # Replace with the published version you want to install.
make deploy IMG=quay.io/3scale-sre/prometheus-exporter-operator:v${VERSION}
```

`make deploy` applies manifests; it does not build or publish the image. Without
an explicit image it selects the development identity `v0.0.0-dev`. It also
updates the image in your local `config/manager/kustomization.yaml`.

- Then create a `PrometheusExporter` resource (examples are in the [examples](../examples/) directory).
- Once tested, delete created operator resources using the following make target:

```bash
$ make undeploy
```

## OLM deploy

- Install OLM and the ServiceMonitor CRD before installing the bundle; see the
  [bundle prerequisites](release.md#prerequisites-this-repository-depends-on).
- To use a published bundle directly instead of the OperatorHub catalog, select
  an existing version. Published image tags include the `v` prefix:

```bash
VERSION=0.9.2 # Replace with the published version you want to install.
operator-sdk run bundle quay.io/3scale-sre/prometheus-exporter-operator-bundle:v${VERSION} --namespace prom-exporter
```

- Then create a `PrometheusExporter` resource (examples are in the [examples](../examples/) directory).
- To test an upgrade, set `NEW_VERSION` to an existing, newer published version
  compatible with the installed release:

```bash
NEW_VERSION= # Set to the newer published version before running the command.
operator-sdk run bundle-upgrade quay.io/3scale-sre/prometheus-exporter-operator-bundle:v${NEW_VERSION:?Set NEW_VERSION first} --namespace prom-exporter
```

See [Release](release.md#where-the-state-lives) for image naming and publication state.
