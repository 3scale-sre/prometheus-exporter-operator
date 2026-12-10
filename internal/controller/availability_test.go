/*
Copyright 2025.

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

package controllers

import (
	"testing"

	monitoringv1alpha1 "github.com/3scale-sre/prometheus-exporter-operator/api/v1alpha1"
	"github.com/go-logr/logr"
	"k8s.io/apimachinery/pkg/api/meta"
	"k8s.io/apimachinery/pkg/runtime/schema"
)

func TestAvailability(t *testing.T) {
	serviceMonitor := schema.GroupVersionKind{Group: "monitoring.coreos.com", Version: "v1", Kind: "ServiceMonitor"}
	grafanaV1Alpha1 := schema.GroupVersionKind{Group: "integreatly.org", Version: "v1alpha1", Kind: "GrafanaDashboard"}
	grafanaV1Beta1 := schema.GroupVersionKind{Group: "grafana.integreatly.org", Version: "v1beta1", Kind: "GrafanaDashboard"}

	for _, tc := range []struct {
		name          string
		apis          []schema.GroupVersionKind
		requested     *monitoringv1alpha1.GrafanaDashboardSpec
		wantSM        bool
		wantDashboard string
	}{
		{
			name:          "nothing installed",
			wantDashboard: "",
		},
		{
			name:          "prometheus operator only, dashboard default",
			apis:          []schema.GroupVersionKind{serviceMonitor},
			wantSM:        true,
			wantDashboard: "",
		},
		{
			name:          "old grafana operator, default request",
			apis:          []schema.GroupVersionKind{grafanaV1Alpha1},
			wantDashboard: "v1alpha1",
		},
		{
			name:          "new grafana operator, default request falls back",
			apis:          []schema.GroupVersionKind{grafanaV1Beta1},
			wantDashboard: "v1beta1",
		},
		{
			name:          "new grafana operator, explicit v1beta1 request",
			apis:          []schema.GroupVersionKind{grafanaV1Beta1},
			requested:     &monitoringv1alpha1.GrafanaDashboardSpec{APIVersion: "v1beta1"},
			wantDashboard: "v1beta1",
		},
		{
			name:          "both installed, request wins",
			apis:          []schema.GroupVersionKind{grafanaV1Alpha1, grafanaV1Beta1},
			requested:     &monitoringv1alpha1.GrafanaDashboardSpec{APIVersion: "v1beta1"},
			wantDashboard: "v1beta1",
		},
		{
			name:          "both installed, default wins",
			apis:          []schema.GroupVersionKind{grafanaV1Alpha1, grafanaV1Beta1},
			wantDashboard: "v1alpha1",
		},
	} {
		tc := tc
		t.Run(tc.name, func(t *testing.T) {
			mapper := meta.NewDefaultRESTMapper([]schema.GroupVersion{})
			for _, gvk := range tc.apis {
				mapper.Add(gvk, meta.RESTScopeNamespace)
			}

			reconciler := &PrometheusExporterReconciler{RESTMapper: mapper}
			spec := &monitoringv1alpha1.PrometheusExporterSpec{Type: monitoringv1alpha1.ExporterTypeMemcached, GrafanaDashboard: tc.requested}

			got := reconciler.availability(logr.Discard(), spec)
			if got.ServiceMonitor != tc.wantSM {
				t.Errorf("ServiceMonitor availability = %v, want %v", got.ServiceMonitor, tc.wantSM)
			}
			if got.GrafanaDashboardAPIVersion != tc.wantDashboard {
				t.Errorf("GrafanaDashboard apiVersion = %q, want %q", got.GrafanaDashboardAPIVersion, tc.wantDashboard)
			}
		})
	}
}
