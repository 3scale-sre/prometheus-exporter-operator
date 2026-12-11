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
	"context"

	"github.com/3scale-sre/basereconciler/reconciler"
	monitoringv1alpha1 "github.com/3scale-sre/prometheus-exporter-operator/api/v1alpha1"
	"github.com/3scale-sre/prometheus-exporter-operator/internal/pkg/generators/prometheusexporter"
	"github.com/go-logr/logr"
	"k8s.io/apimachinery/pkg/api/meta"
	"k8s.io/apimachinery/pkg/runtime/schema"
	ctrl "sigs.k8s.io/controller-runtime"
)

// PrometheusExporterReconciler reconciles a PrometheusExporter object
type PrometheusExporterReconciler struct {
	*reconciler.Reconciler
	RESTMapper meta.RESTMapper
}

// +kubebuilder:rbac:groups=monitoring.3scale.net,namespace=placeholder,resources=prometheusexporters,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=monitoring.3scale.net,namespace=placeholder,resources=prometheusexporters/status,verbs=get;update;patch
// +kubebuilder:rbac:groups=monitoring.3scale.net,namespace=placeholder,resources=prometheusexporters/finalizers,verbs=update
// +kubebuilder:rbac:groups=core,namespace=placeholder,resources=services,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=core,namespace=placeholder,resources=secrets,verbs=get;list;watch
// +kubebuilder:rbac:groups=core,namespace=placeholder,resources=configmaps,verbs=get;list;watch
// +kubebuilder:rbac:groups=apps,namespace=placeholder,resources=deployments,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=monitoring.coreos.com,namespace=placeholder,resources=servicemonitors,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=integreatly.org,namespace=placeholder,resources=grafanadashboards,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=grafana.integreatly.org,namespace=placeholder,resources=grafanadashboards,verbs=get;list;watch;create;update;patch;delete

// Reconcile is part of the main kubernetes reconciliation loop which aims to
// move the current state of the cluster closer to the desired state.
func (r *PrometheusExporterReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	ctx, logger := r.Logger(ctx, "name", req.Name, "namespace", req.Namespace)

	instance := &monitoringv1alpha1.PrometheusExporter{}

	result := r.ManageResourceLifecycle(ctx, req, instance)
	if result.ShouldReturn() {
		return result.Values()
	}

	gen, err := prometheusexporter.NewGenerator(instance, r.availability(logger, &instance.Spec))
	if err != nil {
		return ctrl.Result{}, err
	}

	result = r.ReconcileOwnedResources(ctx, instance, gen.Resources())
	if result.ShouldReturn() {
		return result.Values()
	}

	return ctrl.Result{}, nil
}

// availability resolves which optional APIs this cluster exposes. Resources
// belonging to an API that is not installed are not rendered at all, which is
// what the Ansible implementation did with its per-reconcile API group lookup.
func (r *PrometheusExporterReconciler) availability(
	logger logr.Logger, spec *monitoringv1alpha1.PrometheusExporterSpec) prometheusexporter.Availability {

	availability := prometheusexporter.Availability{
		ServiceMonitor: r.apiAvailable("monitoring.coreos.com", "ServiceMonitor", "v1"),
	}

	grafanaGroups := map[string]string{
		prometheusexporter.GrafanaDashboardV1Alpha1: prometheusexporter.GrafanaDashboardV1Alpha1Group,
		prometheusexporter.GrafanaDashboardV1Beta1:  prometheusexporter.GrafanaDashboardV1Beta1Group,
	}

	requested := prometheusexporter.GrafanaDashboardV1Alpha1
	if spec.GrafanaDashboard != nil && spec.GrafanaDashboard.APIVersion != "" {
		requested = spec.GrafanaDashboard.APIVersion
	}

	if group, ok := grafanaGroups[requested]; ok && r.apiAvailable(group, "GrafanaDashboard", requested) {
		availability.GrafanaDashboardAPIVersion = requested
		return availability
	}

	// The requested API is not installed. Fall back to whichever grafana
	// operator is present instead of failing the reconcile.
	for version, group := range grafanaGroups {
		if version != requested && r.apiAvailable(group, "GrafanaDashboard", version) {
			logger.Info("requested GrafanaDashboard apiVersion is not installed, using the one that is",
				"requested", requested, "using", version)
			availability.GrafanaDashboardAPIVersion = version
			break
		}
	}

	return availability
}

func (r *PrometheusExporterReconciler) apiAvailable(group, kind, version string) bool {
	if r.RESTMapper == nil {
		return false
	}
	_, err := r.RESTMapper.RESTMapping(schema.GroupKind{Group: group, Kind: kind}, version)
	return err == nil
}

// SetupWithManager sets up the controller with the Manager.
func (r *PrometheusExporterReconciler) SetupWithManager(mgr ctrl.Manager) error {
	return reconciler.SetupWithDynamicTypeWatches(r,
		ctrl.NewControllerManagedBy(mgr).
			For(&monitoringv1alpha1.PrometheusExporter{}),
	)
}
