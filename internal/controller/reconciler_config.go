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

package controllers

import (
	"github.com/3scale-sre/basereconciler/config"
	monitoringv1alpha1 "github.com/3scale-sre/prometheus-exporter-operator/api/v1alpha1"
	"k8s.io/apimachinery/pkg/runtime/schema"
)

func init() {
	config.SetAnnotationsDomain(monitoringv1alpha1.AnnotationsDomain)
	config.EnableResourcePruner()

	// The ensure lists are deliberately narrow: the API server (and the
	// prometheus/grafana operators) default and mutate fields this operator does
	// not own, and ensuring them would fight those controllers.
	config.SetDefaultReconcileConfigForGVK(
		schema.FromAPIVersionAndKind("apps/v1", "Deployment"),
		config.ReconcileConfigForGVK{
			EnsureProperties: []string{
				// Annotations are deliberately not ensured: the operator never
				// sets one, and ensuring them would delete whatever another
				// controller adds to the Deployment.
				"metadata.labels",
				"spec.replicas",
				"spec.selector",
				"spec.template.metadata.labels",
				"spec.template.spec",
			},
			IgnoreProperties: []string{
				"spec.template.spec.dnsPolicy",
				"spec.template.spec.schedulerName",
				"spec.template.spec.restartPolicy",
				"spec.template.spec.securityContext",
				"spec.template.spec.terminationGracePeriodSeconds",
				"spec.template.spec.containers[*].terminationMessagePath",
				"spec.template.spec.containers[*].terminationMessagePolicy",
				"spec.template.spec.volumes[*].configMap.defaultMode",
				"spec.template.spec.volumes[*].secret.defaultMode",
			},
		})
	config.SetDefaultReconcileConfigForGVK(
		schema.FromAPIVersionAndKind("v1", "Service"),
		config.ReconcileConfigForGVK{
			EnsureProperties: []string{
				"metadata.labels",
				"spec.type",
				"spec.ports",
				"spec.selector",
			},
		})
	config.SetDefaultReconcileConfigForGVK(
		schema.FromAPIVersionAndKind("monitoring.coreos.com/v1", "ServiceMonitor"),
		config.ReconcileConfigForGVK{
			EnsureProperties: []string{
				"metadata.labels",
				"spec.selector",
				"spec.endpoints",
			},
		})
}
