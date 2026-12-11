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

// Package prometheusexporter generates the Kubernetes objects that a
// PrometheusExporter owns.
package prometheusexporter

import (
	"github.com/3scale-sre/basereconciler/resource"
	monitoringv1alpha1 "github.com/3scale-sre/prometheus-exporter-operator/api/v1alpha1"
	"github.com/3scale-sre/prometheus-exporter-operator/internal/pkg/exporter"
)

// Availability describes which of the optional APIs exist in the cluster.
type Availability struct {
	// ServiceMonitor is true when monitoring.coreos.com/v1 ServiceMonitor exists.
	ServiceMonitor bool

	// GrafanaDashboardAPIVersion is the GrafanaDashboard API version to use, or
	// "" when no grafana operator API is available at all. Valid values are
	// "v1alpha1" (integreatly.org) and "v1beta1" (grafana.integreatly.org).
	GrafanaDashboardAPIVersion string
}

const (
	// GrafanaDashboard API versions this operator can produce.
	GrafanaDashboardV1Alpha1 = "v1alpha1"
	GrafanaDashboardV1Beta1  = "v1beta1"

	// GrafanaDashboardV1Alpha1Group and GrafanaDashboardV1Beta1Group are the API
	// groups that serve each version.
	GrafanaDashboardV1Alpha1Group = "integreatly.org"
	GrafanaDashboardV1Beta1Group  = "grafana.integreatly.org"
)

// Generator builds the owned resources of one PrometheusExporter.
type Generator struct {
	name      string
	namespace string
	spec      *monitoringv1alpha1.PrometheusExporterSpec
	labels    map[string]string

	resolved     exporter.Resolved
	availability Availability
}

// NewGenerator returns a Generator for the given instance.
func NewGenerator(instance *monitoringv1alpha1.PrometheusExporter, availability Availability) (*Generator, error) {
	resolved, err := exporter.Resolve(&instance.Spec, instance.Name)
	if err != nil {
		return nil, err
	}

	gen := &Generator{
		name:         instance.Name,
		namespace:    instance.Namespace,
		spec:         &instance.Spec,
		resolved:     resolved,
		availability: availability,
	}

	name := exporter.DefaultResourceName(resolved.Type, instance.Name)
	gen.labels = map[string]string{
		"prometheus_exporter":      instance.Name,
		"prometheus_exporter_type": string(resolved.Type),
		"app":                      name,
	}

	// The Ansible templates only add the extra label when both key and value
	// are set.
	if extra := instance.Spec.ExtraLabel; extra != nil && extra.Key != "" && extra.Value != "" {
		gen.labels[extra.Key] = extra.Value
	}

	return gen, nil
}

// Resources returns every resource the instance owns. Objects that are not
// returned are pruned by the reconciler, which is how a CR disables its
// ServiceMonitor or GrafanaDashboard.
func (gen *Generator) Resources() []resource.TemplateInterface {
	resources := []resource.TemplateInterface{
		gen.deployment(),
		resource.NewTemplateFromObjectFunction(gen.service),
	}

	if gen.serviceMonitorEnabled() && gen.availability.ServiceMonitor {
		resources = append(resources, resource.NewTemplateFromObjectFunction(gen.serviceMonitor))
	}

	if gen.grafanaDashboardEnabled() && gen.availability.GrafanaDashboardAPIVersion != "" {
		resources = append(resources, gen.grafanaDashboard())
	}

	return resources
}

// resourceName is the name shared by the Deployment, the Service and the
// ServiceMonitor: "prometheus-exporter-<type>-<CR name>".
func (gen *Generator) resourceName() string {
	return exporter.DefaultResourceName(gen.resolved.Type, gen.name)
}

// selectorLabels are the labels the ServiceMonitor uses to find the Service.
func (gen *Generator) selectorLabels() map[string]string {
	return map[string]string{"app": gen.resourceName()}
}

func (gen *Generator) serviceMonitorEnabled() bool {
	if gen.spec.ServiceMonitor == nil || gen.spec.ServiceMonitor.Enabled == nil {
		return true
	}
	return *gen.spec.ServiceMonitor.Enabled
}

func (gen *Generator) serviceMonitorInterval() string {
	if gen.spec.ServiceMonitor == nil || gen.spec.ServiceMonitor.Interval == "" {
		return "30s"
	}
	return gen.spec.ServiceMonitor.Interval
}

func (gen *Generator) grafanaDashboardEnabled() bool {
	if gen.spec.GrafanaDashboard == nil || gen.spec.GrafanaDashboard.Enabled == nil {
		return true
	}
	return *gen.spec.GrafanaDashboard.Enabled
}

func (gen *Generator) grafanaDashboardLabels() (key, value string) {
	key, value = "discovery", "enabled"
	if gd := gen.spec.GrafanaDashboard; gd != nil && gd.Label != nil {
		if gd.Label.Key != "" {
			key = gd.Label.Key
		}
		if gd.Label.Value != "" {
			value = gd.Label.Value
		}
	}
	return key, value
}
