/*
Copyright 2026.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package prometheusexporter

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/3scale-sre/basereconciler/util"
	monitoringv1alpha1 "github.com/3scale-sre/prometheus-exporter-operator/api/v1alpha1"
	"github.com/3scale-sre/prometheus-exporter-operator/internal/pkg/exporter"
	operatorscheme "github.com/3scale-sre/prometheus-exporter-operator/internal/pkg/scheme"
	"github.com/google/go-cmp/cmp"
	monitoringv1 "github.com/prometheus-operator/prometheus-operator/pkg/apis/monitoring/v1"
	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	utilyaml "k8s.io/apimachinery/pkg/util/yaml"
	sigsyaml "sigs.k8s.io/yaml"
)

// This test is the gate for the Ansible -> Go port: it asserts that the Go
// implementation produces the same objects as the Ansible implementation it
// replaces.
//
// The golden files in test/parity/golden were rendered from the Ansible role's
// own Jinja templates (roles/prometheusexporter/templates + exporters/<type>/vars.yml)
// for every exporter type and every fixture CR in test/parity/fixtures. See
// test/parity/README.md.

const (
	fixturesDir = "../../../../test/parity/fixtures"
	goldenDir   = "../../../../test/parity/golden"

	// typesAnnotation selects which exporter types a generic fixture is
	// rendered for; CR-shaped fixtures only get rendered for their own type.
	typesAnnotation = "parity.testdata/exporters"
)

func TestMain(m *testing.M) {
	operatorscheme.BuildAndRegister()
	os.Exit(m.Run())
}

func TestGeneratedResourcesMatchAnsibleGolden(t *testing.T) {
	fixtures, err := filepath.Glob(filepath.Join(fixturesDir, "*.yaml"))
	if err != nil {
		t.Fatalf("listing fixtures: %v", err)
	}
	if len(fixtures) == 0 {
		t.Fatalf("no fixtures found in %s", fixturesDir)
	}

	for _, fixture := range fixtures {
		fixture := fixture
		name := strings.TrimSuffix(filepath.Base(fixture), ".yaml")

		t.Run(name, func(t *testing.T) {
			template := readFixture(t, fixture)

			for _, exporterType := range exporterTypes(t, template) {
				exporterType := exporterType

				t.Run(string(exporterType), func(t *testing.T) {
					instance := template.DeepCopy()
					instance.Spec.Type = exporterType
					compareWithGolden(t, name, instance)
				})
			}
		})
	}
}

func readFixture(t *testing.T, path string) *monitoringv1alpha1.PrometheusExporter {
	t.Helper()

	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("reading fixture %s: %v", path, err)
	}

	instance := &monitoringv1alpha1.PrometheusExporter{}
	if err := sigsyaml.Unmarshal(raw, instance); err != nil {
		t.Fatalf("unmarshalling fixture %s: %v", path, err)
	}
	return instance
}

// exporterTypes returns every type a fixture must be rendered for.
func exporterTypes(t *testing.T, instance *monitoringv1alpha1.PrometheusExporter) []monitoringv1alpha1.ExporterType {
	t.Helper()

	if instance.Annotations[typesAnnotation] != "*" {
		return []monitoringv1alpha1.ExporterType{instance.Spec.Type}
	}

	types := exporter.Types()
	sort.Slice(types, func(i, j int) bool { return types[i] < types[j] })
	return types
}

func compareWithGolden(t *testing.T, fixtureName string, instance *monitoringv1alpha1.PrometheusExporter) {
	t.Helper()

	goldenPath := filepath.Join(goldenDir, fixtureName, string(instance.Spec.Type)+".yaml")
	golden := readGolden(t, goldenPath)

	gen, err := NewGenerator(instance, Availability{
		ServiceMonitor:             true,
		GrafanaDashboardAPIVersion: requestedGrafanaVersion(instance),
	})
	if err != nil {
		t.Fatalf("building generator: %v", err)
	}

	resources := gen.Resources()

	actual := map[string]any{}
	for _, tmpl := range resources {
		obj, err := tmpl.Build(context.Background(), nil, nil)
		if err != nil {
			t.Fatalf("building resource: %v", err)
		}

		// The API client sets apiVersion/kind before sending the object, so the
		// comparison must see them too.
		gvk := tmpl.GetGVK()
		util.SetTypeMeta(obj, gvk)

		kind := gvk.Kind
		actual[kind] = canonical(t, obj)
		if kind == "GrafanaDashboard" {
			normalizeDashboardJSON(t, actual[kind])
		}
	}

	if diff := cmp.Diff(golden, actual); diff != "" {
		t.Fatalf("generated objects differ from the Ansible golden (%s)\n%s", goldenPath, diff)
	}
}

// requestedGrafanaVersion is the apiVersion the fixture asks for, defaulting to
// the value the Ansible template defaulted to.
func requestedGrafanaVersion(instance *monitoringv1alpha1.PrometheusExporter) string {
	if gd := instance.Spec.GrafanaDashboard; gd != nil && gd.APIVersion != "" {
		return gd.APIVersion
	}
	return GrafanaDashboardV1Alpha1
}

// canonical converts an object to its JSON map representation, so a golden
// document and a generated object are compared after passing through the same
// typed round trip (which normalises omitted zero values on both sides).
func canonical(t *testing.T, obj any) map[string]any {
	t.Helper()

	raw, err := json.Marshal(obj)
	if err != nil {
		t.Fatalf("marshalling %T: %v", obj, err)
	}

	out := map[string]any{}
	if err := json.Unmarshal(raw, &out); err != nil {
		t.Fatalf("unmarshalling %T: %v", obj, err)
	}
	return out
}

// readGolden reads a golden multi-document file and returns the documents
// keyed by kind.
func readGolden(t *testing.T, path string) map[string]any {
	t.Helper()

	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("reading golden %s: %v", path, err)
	}

	out := map[string]any{}
	decoder := utilyaml.NewYAMLOrJSONDecoder(strings.NewReader(string(raw)), 4096)

	for {
		doc := map[string]any{}
		if err := decoder.Decode(&doc); err != nil {
			if errors.Is(err, io.EOF) {
				break
			}
			t.Fatalf("decoding golden %s: %v", path, err)
		}
		if len(doc) == 0 {
			continue
		}

		kind, _ := doc["kind"].(string)
		encoded, err := json.Marshal(doc)
		if err != nil {
			t.Fatalf("re-encoding golden %s: %v", path, err)
		}

		switch kind {
		case "Deployment":
			obj := &appsv1.Deployment{}
			if err := json.Unmarshal(encoded, obj); err != nil {
				t.Fatalf("decoding Deployment: %v", err)
			}
			out[kind] = canonical(t, obj)
		case "Service":
			obj := &corev1.Service{}
			if err := json.Unmarshal(encoded, obj); err != nil {
				t.Fatalf("decoding Service: %v", err)
			}
			// The Ansible templates never rendered servicePort.protocol, so the
			// value in the cluster always came from the API server default. Apply
			// the same default to the golden side; the operator states it
			// explicitly to avoid reconciling against a defaulted field.
			for i := range obj.Spec.Ports {
				if obj.Spec.Ports[i].Protocol == "" {
					obj.Spec.Ports[i].Protocol = corev1.ProtocolTCP
				}
			}
			out[kind] = canonical(t, obj)
		case "ServiceMonitor":
			obj := &monitoringv1.ServiceMonitor{}
			if err := json.Unmarshal(encoded, obj); err != nil {
				t.Fatalf("decoding ServiceMonitor: %v", err)
			}
			// The Ansible templates never rendered relabelings[].action; the
			// prometheus-operator CRD defaulted it to "replace" in the cluster.
			for i := range obj.Spec.Endpoints {
				for j := range obj.Spec.Endpoints[i].RelabelConfigs {
					if obj.Spec.Endpoints[i].RelabelConfigs[j].Action == "" {
						obj.Spec.Endpoints[i].RelabelConfigs[j].Action = "replace"
					}
				}
			}
			out[kind] = canonical(t, obj)
		case "GrafanaDashboard":
			normalizeDashboardJSON(t, doc)
			out[kind] = doc
		default:
			t.Fatalf("unexpected kind %q in golden %s", kind, path)
		}
	}

	return out
}

// normalizeDashboardJSON replaces the dashboard's JSON payload with its parsed
// form, so the whitespace of the YAML block scalar the Ansible templates
// produced does not matter.
func normalizeDashboardJSON(t *testing.T, document any) {
	t.Helper()

	doc, ok := document.(map[string]any)
	if !ok {
		t.Fatalf("dashboard is not an object: %T", document)
	}

	spec, ok := doc["spec"].(map[string]any)
	if !ok {
		t.Fatalf("dashboard has no spec")
	}
	jsonText, ok := spec["json"].(string)
	if !ok {
		t.Fatalf("dashboard has no spec.json string")
	}

	var parsed any
	if err := json.Unmarshal([]byte(jsonText), &parsed); err != nil {
		t.Fatalf("invalid dashboard JSON: %v", err)
	}
	spec["json"] = parsed

	// The generated object goes through the typed ObjectMeta (which serialises a
	// null creationTimestamp) while the golden document never had one.
	dropNullCreationTimestamps(doc)
}

func dropNullCreationTimestamps(value any) {
	switch typed := value.(type) {
	case map[string]any:
		if ts, ok := typed["creationTimestamp"]; ok && ts == nil {
			delete(typed, "creationTimestamp")
		}
		for _, v := range typed {
			dropNullCreationTimestamps(v)
		}
	case []any:
		for _, v := range typed {
			dropNullCreationTimestamps(v)
		}
	}
}
