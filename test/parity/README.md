# Ansible → Go parity testdata

This directory is the acceptance gate for the port of the operator from an
Ansible-based operator-sdk layout to a Go controller-runtime/basereconciler one.

`internal/pkg/generators/prometheusexporter/parity_test.go` asserts that the Go
generators produce exactly the objects the Ansible implementation produced: same
names, labels, container env/args/volumes, probes, resources, ServiceMonitor
endpoints and dashboard payloads.

## How the golden files were produced

`golden/` was rendered **from the Ansible implementation's own Jinja templates**
by a throwaway harness (`zz-ignore/peo-go-port-golden-render/render.py` in the
worktree that performed the port, not part of this repository). For each fixture
and each exporter type the harness:

1. loads `roles/prometheusexporter/defaults/main.yml` (role defaults),
2. loads `roles/prometheusexporter/exporters/<type>/vars.yml` (`include_vars`),
3. converts the fixture CR spec to `snake_case` variables, the way the
   ansible-operator passes them,
4. renders `deployment.yml.j2`, `service.yml.j2`, `servicemonitor.yml.j2` and
   `grafanadashboard.yml.j2` with Jinja2 (`ChainableUndefined`, to mirror
   Ansible's undefined chaining) and resolves variables recursively, which is
   what Ansible does for nested `{{ }}` values in a vars file.

Ansible semantics that were verified rather than assumed:

* a `vars.yml` value such as `"prometheus-exporter-{{ type }}-{{ ansible_operator_meta.name }}"`
  **is** expanded (checked with `ansible-playbook`), so the default Secret and
  ConfigMap names are `prometheus-exporter-<type>-<CR name>`;
* `serviceMonitor.enabled=false` and `grafanaDashboard.enabled=false` delete the
  object instead of creating it, so those documents are absent from the golden;
* the dashboard `spec.json` is a folded YAML block scalar; the test parses the
  JSON, so the block-scalar whitespace is not part of the contract;
* the sendgrid exporter receives the Python-style boolean strings `True`/`False`.

## Fixtures

| Fixture | Purpose |
|---|---|
| `minimal.yaml` | every default path, rendered for every exporter type |
| `full.yaml` | every CR field set to a non-default value, for every type |
| `disabled.yaml` | `serviceMonitor.enabled=false` and `grafanaDashboard.enabled=false` |
| `platform-cloudwatch.yaml` | the live `pro-base-cw` CR from the platform repo |

Fixtures annotated with `parity.testdata/exporters: "*"` are rendered for all
exporter types; the rest only for the type they declare.

## When these files may be regenerated

Once, if the Go implementation intentionally changes an object (for example a
new default image version for an exporter type). A diff in `golden/` must then
come with the corresponding change in `internal/pkg/exporter` and a note in the
commit message — the point of the directory is that such a change is never
silent.
