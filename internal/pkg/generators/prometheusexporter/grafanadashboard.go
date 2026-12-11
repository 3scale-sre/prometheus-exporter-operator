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
	"fmt"

	"github.com/3scale-sre/basereconciler/resource"
	"github.com/3scale-sre/prometheus-exporter-operator/internal/pkg/exporter"
	grafanav1alpha1 "github.com/3scale-sre/prometheus-exporter-operator/internal/pkg/grafana/v1alpha1"
	grafanav1beta1 "github.com/3scale-sre/prometheus-exporter-operator/internal/pkg/grafana/v1beta1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"
)

// grafanaDashboard returns the GrafanaDashboard template for the grafana
// operator version that is installed. It is reconciled with merge patches: the
// Go types only model the fields this operator manages, and a merge patch keeps
// everything else the grafana operator put in the object.
func (gen *Generator) grafanaDashboard() resource.TemplateInterface {
	if gen.availability.GrafanaDashboardAPIVersion == GrafanaDashboardV1Beta1 {
		return gen.grafanaDashboardV1Beta1()
	}
	return gen.grafanaDashboardV1Alpha1()
}

func (gen *Generator) grafanaDashboardName() string {
	return fmt.Sprintf("prometheus-exporter-%s", gen.resolved.Type)
}

func (gen *Generator) grafanaDashboardV1Alpha1() *resource.Template[*grafanav1alpha1.GrafanaDashboard] {
	key, value := gen.grafanaDashboardLabels()

	return resource.NewTemplate(func(client.Object) (*grafanav1alpha1.GrafanaDashboard, error) {
		dashboardJSON, err := exporter.DashboardJSON(gen.resolved.Type, gen.namespace, gen.resolved.ProbeTargetLabel)
		if err != nil {
			return nil, err
		}

		return &grafanav1alpha1.GrafanaDashboard{
			ObjectMeta: metav1.ObjectMeta{
				Name:      gen.grafanaDashboardName(),
				Namespace: gen.namespace,
				Labels: map[string]string{
					"prometheus_exporter_type": string(gen.resolved.Type),
					// grafana-operator v4 discovers dashboards through a label.
					key: value,
				},
			},
			Spec: grafanav1alpha1.GrafanaDashboardSpec{Json: dashboardJSON},
		}, nil
	}).WithEnsureProperties([]resource.Property{
		"metadata.labels",
		"spec.json",
	}).WithModifyOp(resource.ModifyOpPatch)
}

func (gen *Generator) grafanaDashboardV1Beta1() *resource.Template[*grafanav1beta1.GrafanaDashboard] {
	key, value := gen.grafanaDashboardLabels()

	return resource.NewTemplate(func(client.Object) (*grafanav1beta1.GrafanaDashboard, error) {
		dashboardJSON, err := exporter.DashboardJSON(gen.resolved.Type, gen.namespace, gen.resolved.ProbeTargetLabel)
		if err != nil {
			return nil, err
		}

		return &grafanav1beta1.GrafanaDashboard{
			ObjectMeta: metav1.ObjectMeta{
				Name:      gen.grafanaDashboardName(),
				Namespace: gen.namespace,
				Labels: map[string]string{
					"prometheus_exporter_type": string(gen.resolved.Type),
				},
			},
			Spec: grafanav1beta1.GrafanaDashboardSpec{
				Json:                      dashboardJSON,
				AllowCrossNamespaceImport: true,
				InstanceSelector: &metav1.LabelSelector{
					// grafana-operator v5 discovers dashboards through a selector.
					MatchLabels: map[string]string{key: value},
				},
			},
		}, nil
	}).WithEnsureProperties([]resource.Property{
		"metadata.labels",
		"spec.json",
		"spec.allowCrossNamespaceImport",
		"spec.instanceSelector",
	}).WithModifyOp(resource.ModifyOpPatch)
}
