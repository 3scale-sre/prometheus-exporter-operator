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

package prometheusexporter

import (
	monitoringv1 "github.com/prometheus-operator/prometheus-operator/pkg/apis/monitoring/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

func (gen *Generator) serviceMonitor() *monitoringv1.ServiceMonitor {
	name := gen.resourceName()

	return &monitoringv1.ServiceMonitor{
		ObjectMeta: metav1.ObjectMeta{
			Name:      name,
			Namespace: gen.namespace,
			Labels:    gen.labels,
		},
		Spec: monitoringv1.ServiceMonitorSpec{
			Selector: metav1.LabelSelector{MatchLabels: gen.selectorLabels()},
			Endpoints: []monitoringv1.Endpoint{
				{
					Interval: monitoringv1.Duration(gen.serviceMonitorInterval()),
					Port:     metricsPortName,
					Path:     "/metrics",
					RelabelConfigs: []monitoringv1.RelabelConfig{
						{
							SourceLabels: []monitoringv1.LabelName{"__meta_kubernetes_service_label_prometheus_exporter"},
							TargetLabel:  "prometheus_exporter",
							// The prometheus-operator CRD defaults this to replace;
							// stating it keeps the desired state equal to the stored one.
							Action: "replace",
						},
						{
							SourceLabels: []monitoringv1.LabelName{"__meta_kubernetes_service_label_prometheus_exporter_type"},
							TargetLabel:  "prometheus_exporter_type",
							Action:       "replace",
						},
					},
				},
			},
		},
	}
}
