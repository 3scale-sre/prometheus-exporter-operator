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

// Package exporter holds everything that is specific to a prometheus exporter
// flavour: the per-type defaults, the type specific container configuration and
// the grafana dashboards.
//
// The values in defaults are the contract with the Ansible implementation this
// operator replaces: they come from roles/prometheusexporter/exporters/<type>/vars.yml
// and are asserted against golden manifests rendered from those very templates.
package exporter

import (
	"fmt"

	monitoringv1alpha1 "github.com/3scale-sre/prometheus-exporter-operator/api/v1alpha1"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/api/resource"
	"k8s.io/utils/ptr"
)

// Probe is the resolved liveness/readiness configuration of an exporter.
type Probe struct {
	TimeoutSeconds   int32
	PeriodSeconds    int32
	SuccessThreshold int32
	FailureThreshold int32
}

// Defaults are the per-type values kept in the Ansible implementation's
// roles/prometheusexporter/exporters/<type>/vars.yml. Fields that do not apply
// to a type keep their zero value.
type Defaults struct {
	ImageName    string
	ImageVersion string
	Port         int32
	Liveness     Probe
	Readiness    Probe
	Requests     corev1.ResourceList
	Limits       corev1.ResourceList

	// DBHost and DBPort are the default database endpoint of the type.
	DBHost string
	DBPort int32

	// LogLevel and ProbeTargetLabel are the defaults of the probe exporter.
	LogLevel         string
	ProbeTargetLabel string

	// Sendgrid defaults.
	SendgridAccumulatedMetrics bool
	SendgridLocation           string
	SendgridTimeOffset         int32
}

var defaults = map[monitoringv1alpha1.ExporterType]Defaults{
	monitoringv1alpha1.ExporterTypeMemcached: {
		ImageName: "prom/memcached-exporter", ImageVersion: "v0.15.0", Port: 9150,
		Liveness:  Probe{TimeoutSeconds: 3, PeriodSeconds: 15, SuccessThreshold: 1, FailureThreshold: 5},
		Readiness: Probe{TimeoutSeconds: 3, PeriodSeconds: 30, SuccessThreshold: 1, FailureThreshold: 5},
		Requests:  resources("25m", "32Mi"), Limits: resources("200m", "64Mi"),
		DBHost: "system-memcache", DBPort: 11211,
	},
	monitoringv1alpha1.ExporterTypeRedis: {
		ImageName: "oliver006/redis_exporter", ImageVersion: "v1.66.0", Port: 9121,
		Liveness:  Probe{TimeoutSeconds: 3, PeriodSeconds: 15, SuccessThreshold: 1, FailureThreshold: 5},
		Readiness: Probe{TimeoutSeconds: 3, PeriodSeconds: 30, SuccessThreshold: 1, FailureThreshold: 5},
		Requests:  resources("25m", "32Mi"), Limits: resources("200m", "64Mi"),
		DBHost: "backend-redis", DBPort: 6379,
	},
	monitoringv1alpha1.ExporterTypeMySQL: {
		// v0.15 and above introduce breaking changes, replacing the connection
		// string secret with a .my.cnf based configuration.
		ImageName: "prom/mysqld-exporter", ImageVersion: "v0.14.0", Port: 9104,
		Liveness:  Probe{TimeoutSeconds: 3, PeriodSeconds: 15, SuccessThreshold: 1, FailureThreshold: 5},
		Readiness: Probe{TimeoutSeconds: 3, PeriodSeconds: 30, SuccessThreshold: 1, FailureThreshold: 5},
		Requests:  resources("100m", "32Mi"), Limits: resources("300m", "64Mi"),
	},
	monitoringv1alpha1.ExporterTypePostgreSQL: {
		ImageName: "quay.io/prometheuscommunity/postgres-exporter", ImageVersion: "v0.16.0", Port: 9187,
		Liveness:  Probe{TimeoutSeconds: 3, PeriodSeconds: 15, SuccessThreshold: 1, FailureThreshold: 5},
		Readiness: Probe{TimeoutSeconds: 3, PeriodSeconds: 30, SuccessThreshold: 1, FailureThreshold: 5},
		Requests:  resources("25m", "32Mi"), Limits: resources("200m", "64Mi"),
	},
	monitoringv1alpha1.ExporterTypeSphinx: {
		ImageName: "foxdalas/sphinx-exporter", ImageVersion: "v0.3.0", Port: 9247,
		Liveness:  Probe{TimeoutSeconds: 3, PeriodSeconds: 15, SuccessThreshold: 1, FailureThreshold: 5},
		Readiness: Probe{TimeoutSeconds: 3, PeriodSeconds: 30, SuccessThreshold: 1, FailureThreshold: 5},
		Requests:  resources("25m", "32Mi"), Limits: resources("200m", "64Mi"),
		DBHost: "system-sphinx", DBPort: 9306,
	},
	monitoringv1alpha1.ExporterTypeManticore: {
		ImageName: "manticoresearch/prometheus-exporter", ImageVersion: "6.3.2.0", Port: 8081,
		Liveness:  Probe{TimeoutSeconds: 3, PeriodSeconds: 15, SuccessThreshold: 1, FailureThreshold: 5},
		Readiness: Probe{TimeoutSeconds: 3, PeriodSeconds: 30, SuccessThreshold: 1, FailureThreshold: 5},
		Requests:  resources("25m", "32Mi"), Limits: resources("200m", "64Mi"),
		DBHost: "system-searchd", DBPort: 9306,
	},
	monitoringv1alpha1.ExporterTypeES: {
		ImageName: "quay.io/prometheuscommunity/elasticsearch-exporter", ImageVersion: "v1.8.0", Port: 9114,
		Liveness:  Probe{TimeoutSeconds: 10, PeriodSeconds: 15, SuccessThreshold: 1, FailureThreshold: 5},
		Readiness: Probe{TimeoutSeconds: 10, PeriodSeconds: 30, SuccessThreshold: 1, FailureThreshold: 5},
		Requests:  resources("25m", "64Mi"), Limits: resources("750m", "128Mi"),
		DBHost: "http://elasticsearch", DBPort: 9200,
	},
	monitoringv1alpha1.ExporterTypeCloudwatch: {
		ImageName: "prom/cloudwatch-exporter", ImageVersion: "v0.16.0", Port: 9106,
		Liveness:  Probe{TimeoutSeconds: 45, PeriodSeconds: 60, SuccessThreshold: 1, FailureThreshold: 5},
		Readiness: Probe{TimeoutSeconds: 45, PeriodSeconds: 60, SuccessThreshold: 1, FailureThreshold: 5},
		Requests:  resources("50m", "128Mi"), Limits: resources("500m", "256Mi"),
	},
	monitoringv1alpha1.ExporterTypeProbe: {
		ImageName: "quay.io/prometheus/blackbox-exporter", ImageVersion: "v0.25.0", Port: 9115,
		Liveness:  Probe{TimeoutSeconds: 3, PeriodSeconds: 15, SuccessThreshold: 1, FailureThreshold: 5},
		Readiness: Probe{TimeoutSeconds: 3, PeriodSeconds: 30, SuccessThreshold: 1, FailureThreshold: 5},
		Requests:  resources("25m", "32Mi"), Limits: resources("250m", "64Mi"),
		LogLevel: "debug", ProbeTargetLabel: "instance",
	},
	monitoringv1alpha1.ExporterTypeSendgrid: {
		ImageName: "quay.io/3scale-sre/sendgrid-stats-exporter", ImageVersion: "v0.1.0", Port: 9154,
		Liveness:  Probe{TimeoutSeconds: 3, PeriodSeconds: 15, SuccessThreshold: 1, FailureThreshold: 5},
		Readiness: Probe{TimeoutSeconds: 3, PeriodSeconds: 30, SuccessThreshold: 1, FailureThreshold: 5},
		Requests:  resources("100m", "128Mi"), Limits: resources("200m", "256Mi"),
		SendgridAccumulatedMetrics: true,
	},
}

func resources(cpu, memory string) corev1.ResourceList {
	return corev1.ResourceList{
		corev1.ResourceCPU:    resource.MustParse(cpu),
		corev1.ResourceMemory: resource.MustParse(memory),
	}
}

// Get returns the defaults of the given exporter type.
func Get(t monitoringv1alpha1.ExporterType) (Defaults, error) {
	d, ok := defaults[t]
	if !ok {
		return Defaults{}, fmt.Errorf("unsupported prometheus exporter type: %q", t)
	}
	return d, nil
}

// Types returns every supported exporter type.
func Types() []monitoringv1alpha1.ExporterType {
	types := make([]monitoringv1alpha1.ExporterType, 0, len(defaults))
	for t := range defaults {
		types = append(types, t)
	}
	return types
}

// Resolved is one PrometheusExporter with the per-type defaults applied.
type Resolved struct {
	Type      monitoringv1alpha1.ExporterType
	Image     string
	Port      int32
	Liveness  Probe
	Readiness Probe
	Resources corev1.ResourceRequirements

	DBHost      string
	DBPort      int32
	DBCheckKeys string

	DBConnectionStringSecretName  string
	AWSCredentialsSecretName      string
	ConfigurationConfigMapName    string
	ConfigurationSecretName       string
	SendgridCredentialsSecretName string

	SendgridAccumulatedMetrics bool
	SendgridLocation           string
	SendgridTimeOffset         int32

	LogLevel         string
	ProbeTargetLabel string
}

// Resolve applies the CR overrides on top of the per-type defaults.
func Resolve(spec *monitoringv1alpha1.PrometheusExporterSpec, name string) (Resolved, error) {
	d, err := Get(spec.Type)
	if err != nil {
		return Resolved{}, err
	}

	// The Ansible defaults pointed every secret/configmap reference at
	// "prometheus-exporter-<type>-<CR name>".
	defaultName := DefaultResourceName(spec.Type, name)

	r := Resolved{
		Type:      spec.Type,
		Image:     d.ImageName + ":" + d.ImageVersion,
		Port:      d.Port,
		Liveness:  d.Liveness,
		Readiness: d.Readiness,
		Resources: corev1.ResourceRequirements{Requests: d.Requests, Limits: d.Limits},

		DBHost:                        d.DBHost,
		DBPort:                        d.DBPort,
		ConfigurationConfigMapName:    defaultName,
		DBConnectionStringSecretName:  defaultName,
		AWSCredentialsSecretName:      defaultName,
		SendgridCredentialsSecretName: defaultName,

		SendgridAccumulatedMetrics: d.SendgridAccumulatedMetrics,
		SendgridLocation:           d.SendgridLocation,
		SendgridTimeOffset:         d.SendgridTimeOffset,

		LogLevel:         d.LogLevel,
		ProbeTargetLabel: d.ProbeTargetLabel,
	}

	if spec.Image != nil {
		r.Image = ptr.Deref(&spec.Image.Name, d.ImageName) + ":" + ptr.Deref(&spec.Image.Version, d.ImageVersion)
	}
	r.Port = ptr.Deref(spec.Port, d.Port)
	r.Liveness = mergeProbe(spec.LivenessProbe, d.Liveness)
	r.Readiness = mergeProbe(spec.ReadinessProbe, d.Readiness)
	if spec.Resources != nil {
		r.Resources = *spec.Resources
	}

	r.DBHost = ptr.Deref(spec.DBHost, d.DBHost)
	r.DBPort = ptr.Deref(spec.DBPort, d.DBPort)
	r.DBCheckKeys = ptr.Deref(spec.DBCheckKeys, "")

	r.DBConnectionStringSecretName = ptr.Deref(spec.DBConnectionStringSecretName, r.DBConnectionStringSecretName)
	r.AWSCredentialsSecretName = ptr.Deref(spec.AWSCredentialsSecretName, r.AWSCredentialsSecretName)
	r.ConfigurationConfigMapName = ptr.Deref(spec.ConfigurationConfigmapName, r.ConfigurationConfigMapName)
	r.ConfigurationSecretName = ptr.Deref(spec.ConfigurationSecretName, "")
	r.SendgridCredentialsSecretName = ptr.Deref(spec.SendgridCredentialsSecretName, r.SendgridCredentialsSecretName)

	r.SendgridAccumulatedMetrics = ptr.Deref(spec.SendgridAccumulatedMetrics, d.SendgridAccumulatedMetrics)
	r.SendgridLocation = ptr.Deref(spec.SendgridLocation, d.SendgridLocation)
	r.SendgridTimeOffset = ptr.Deref(spec.SendgridTimeOffset, d.SendgridTimeOffset)

	r.LogLevel = ptr.Deref(spec.LogLevel, d.LogLevel)
	r.ProbeTargetLabel = ptr.Deref(spec.ProbeTargetLabel, d.ProbeTargetLabel)

	return r, nil
}

func mergeProbe(override *monitoringv1alpha1.ProbeSpec, d Probe) Probe {
	if override == nil {
		return d
	}
	return Probe{
		TimeoutSeconds:   ptr.Deref(override.TimeoutSeconds, d.TimeoutSeconds),
		PeriodSeconds:    ptr.Deref(override.PeriodSeconds, d.PeriodSeconds),
		SuccessThreshold: ptr.Deref(override.SuccessThreshold, d.SuccessThreshold),
		FailureThreshold: ptr.Deref(override.FailureThreshold, d.FailureThreshold),
	}
}

// DefaultResourceName is the name the Ansible implementation defaulted the
// Secret/ConfigMap references to: "prometheus-exporter-<type>-<CR name>".
func DefaultResourceName(t monitoringv1alpha1.ExporterType, name string) string {
	return fmt.Sprintf("prometheus-exporter-%s-%s", t, name)
}
