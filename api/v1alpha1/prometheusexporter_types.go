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

package v1alpha1

import (
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// ExporterType is the prometheus exporter flavour managed by a PrometheusExporter.
// +kubebuilder:validation:Optional
type ExporterType string

const (
	ExporterTypeMemcached  ExporterType = "memcached"
	ExporterTypeRedis      ExporterType = "redis"
	ExporterTypeMySQL      ExporterType = "mysql"
	ExporterTypePostgreSQL ExporterType = "postgresql"
	ExporterTypeSphinx     ExporterType = "sphinx"
	ExporterTypeManticore  ExporterType = "manticore"
	ExporterTypeES         ExporterType = "es"
	ExporterTypeCloudwatch ExporterType = "cloudwatch"
	ExporterTypeProbe      ExporterType = "probe"
	ExporterTypeSendgrid   ExporterType = "sendgrid"
)

// ServiceMonitorSpec configures the generated ServiceMonitor.
type ServiceMonitorSpec struct {
	// Create (true) or not (false) ServiceMonitor object
	// +optional
	Enabled *bool `json:"enabled,omitempty"`

	// Prometheus scrape interval (example 30s)
	// +optional
	Interval string `json:"interval,omitempty"`
}

// GrafanaDashboardLabelSpec is the label used by the grafana operator to
// discover dashboards.
type GrafanaDashboardLabelSpec struct {
	// Label key used by grafana-operator for dashboard discovery
	// +optional
	Key string `json:"key,omitempty"`

	// Label value used by grafana-operator for dashboard discovery
	// +optional
	Value string `json:"value,omitempty"`
}

// GrafanaDashboardSpec configures the generated GrafanaDashboard.
type GrafanaDashboardSpec struct {
	// Create (true) or not (false) GrafanaDashboard object
	// +optional
	Enabled *bool `json:"enabled,omitempty"`

	// Grafana operator discovery label
	// +optional
	Label *GrafanaDashboardLabelSpec `json:"label,omitempty"`

	// GrafanaDashboard custom resource apiVersion
	// +optional
	// +kubebuilder:validation:Enum=v1alpha1;v1beta1
	APIVersion string `json:"apiVersion,omitempty"`
}

// ExtraLabelSpec is an additional label set on every generated object.
type ExtraLabelSpec struct {
	// Add extra label key to all created resources
	// +optional
	Key string `json:"key,omitempty"`

	// Add extra label value to all created resources
	// +optional
	Value string `json:"value,omitempty"`
}

// ImageSpec overrides the exporter image.
type ImageSpec struct {
	// Prometheus exporter image name
	// +optional
	Name string `json:"name,omitempty"`

	// Prometheus exporter image tag version
	// +optional
	Version string `json:"version,omitempty"`
}

// ProbeSpec overrides the exporter probes.
type ProbeSpec struct {
	// Number of seconds after which the probe times out
	// +optional
	TimeoutSeconds *int32 `json:"timeoutSeconds,omitempty"`

	// How often (in seconds) to perform the probe
	// +optional
	PeriodSeconds *int32 `json:"periodSeconds,omitempty"`

	// Minimum consecutive successes for the probe to be considered successful after having failed
	// +optional
	SuccessThreshold *int32 `json:"successThreshold,omitempty"`

	// Minimum consecutive failures for the probe to be considered failed after having succeeded
	// +optional
	FailureThreshold *int32 `json:"failureThreshold,omitempty"`
}

// Unknown fields are preserved by the API server: the Ansible implementation this
// operator replaces generated a permissive schema, and the custom resources in
// the clusters may carry fields that are not part of the Go types.

// PrometheusExporterSpec defines the desired state of PrometheusExporter.
// +kubebuilder:pruning:PreserveUnknownFields
type PrometheusExporterSpec struct {
	// Supported prometheus-exporter types: memcached, redis, mysql, postgresql,
	// sphinx, es, cloudwatch, probe, sendgrid, manticore
	Type ExporterType `json:"type"`

	// ServiceMonitor configuration
	// +optional
	ServiceMonitor *ServiceMonitorSpec `json:"serviceMonitor,omitempty"`

	// GrafanaDashboard configuration
	// +optional
	GrafanaDashboard *GrafanaDashboardSpec `json:"grafanaDashboard,omitempty"`

	// Additional label added to every generated object
	// +optional
	ExtraLabel *ExtraLabelSpec `json:"extraLabel,omitempty"`

	// Prometheus exporter image override
	// +optional
	Image *ImageSpec `json:"image,omitempty"`

	// Prometheus exporter metrics port
	// +optional
	Port *int32 `json:"port,omitempty"`

	// Override resource requests and limits
	// +optional
	Resources *corev1.ResourceRequirements `json:"resources,omitempty"`

	// Liveness probe override
	// +optional
	LivenessProbe *ProbeSpec `json:"livenessProbe,omitempty"`

	// Readiness probe override
	// +optional
	ReadinessProbe *ProbeSpec `json:"readinessProbe,omitempty"`

	// Map of nodeSelector key-value pairs
	// +optional
	NodeSelector map[string]string `json:"nodeSelector,omitempty"`

	// Taints and Tolerations
	// +optional
	Tolerations []corev1.Toleration `json:"tolerations,omitempty"`

	// Database host (could be a k8s service or any internal/external DNS endpoint)
	// +optional
	DBHost *string `json:"dbHost,omitempty"`

	// Database port
	// +optional
	DBPort *int32 `json:"dbPort,omitempty"`

	// Optional redis specific keys to check
	// +optional
	DBCheckKeys *string `json:"dbCheckKeys,omitempty"`

	// Secret name containing the connection string definition (DATA_SOURCE_NAME)
	// +optional
	DBConnectionStringSecretName *string `json:"dbConnectionStringSecretName,omitempty"`

	// Secret name containing AWS IAM credentials
	// +optional
	AWSCredentialsSecretName *string `json:"awsCredentialsSecretName,omitempty"`

	// ConfigMap name containing the exporter config.yml
	// +optional
	ConfigurationConfigmapName *string `json:"configurationConfigmapName,omitempty"`

	// Optional Secret name containing the exporter config.yml. Replaces
	// configurationConfigmapName when set.
	// +optional
	ConfigurationSecretName *string `json:"configurationSecretName,omitempty"`

	// Secret name containing Sendgrid username/apikey
	// +optional
	SendgridCredentialsSecretName *string `json:"sendgridCredentialsSecretName,omitempty"`

	// Monthly accumulated metrics (true) instead of daily metrics (false)
	// +optional
	SendgridAccumulatedMetrics *bool `json:"sendgridAccumulatedMetrics,omitempty"`

	// Time zone (empty means UTC)
	// +optional
	SendgridLocation *string `json:"sendgridLocation,omitempty"`

	// Offset in seconds from UTC (needed along with location)
	// +optional
	SendgridTimeOffset *int32 `json:"sendgridTimeOffset,omitempty"`

	// Log level of the exporter (debug/info)
	// +optional
	// +kubebuilder:validation:Enum=info;debug
	LogLevel *string `json:"logLevel,omitempty"`

	// Prometheus label used to distinguish among monitored targets on the
	// grafana dashboard
	// +optional
	ProbeTargetLabel *string `json:"probeTargetLabel,omitempty"`
}

// PrometheusExporterStatus defines the observed state of PrometheusExporter.
// +kubebuilder:pruning:PreserveUnknownFields
type PrometheusExporterStatus struct{}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:resource:path=prometheusexporters,scope=Namespaced
// +operator-sdk:csv:customresourcedefinitions:displayName="PrometheusExporter"

// PrometheusExporter is the Schema for the prometheusexporters API
type PrometheusExporter struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   PrometheusExporterSpec   `json:"spec,omitempty"`
	Status PrometheusExporterStatus `json:"status,omitempty"`
}

// +kubebuilder:object:root=true

// PrometheusExporterList contains a list of PrometheusExporter
type PrometheusExporterList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []PrometheusExporter `json:"items"`
}

func init() {
	SchemeBuilder.Register(&PrometheusExporter{}, &PrometheusExporterList{})
}
