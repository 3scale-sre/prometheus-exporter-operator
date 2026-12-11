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

package scheme

import (
	runtimeconfig "github.com/3scale-sre/basereconciler/runtimeconfig"
	monitoringv1alpha1 "github.com/3scale-sre/prometheus-exporter-operator/api/v1alpha1"
	grafanav1alpha1 "github.com/3scale-sre/prometheus-exporter-operator/internal/pkg/grafana/v1alpha1"
	grafanav1beta1 "github.com/3scale-sre/prometheus-exporter-operator/internal/pkg/grafana/v1beta1"
	monitoringv1 "github.com/prometheus-operator/prometheus-operator/pkg/apis/monitoring/v1"
	"k8s.io/apimachinery/pkg/runtime"
	utilruntime "k8s.io/apimachinery/pkg/util/runtime"
	clientgoscheme "k8s.io/client-go/kubernetes/scheme"
)

// BuildAndRegister returns the scheme used by the manager and registers it as
// the basereconciler default scheme.
func BuildAndRegister() *runtime.Scheme {
	scheme := runtime.NewScheme()
	utilruntime.Must(clientgoscheme.AddToScheme(scheme))
	utilruntime.Must(monitoringv1alpha1.AddToScheme(scheme))
	utilruntime.Must(monitoringv1.AddToScheme(scheme))
	utilruntime.Must(grafanav1alpha1.AddToScheme(scheme))
	utilruntime.Must(grafanav1beta1.AddToScheme(scheme))

	runtimeconfig.SetDefaultScheme(scheme)

	return scheme
}
