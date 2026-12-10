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

package exporter

import (
	"fmt"
	"strconv"

	monitoringv1alpha1 "github.com/3scale-sre/prometheus-exporter-operator/api/v1alpha1"
	corev1 "k8s.io/api/core/v1"
)

// Container holds the exporter-type specific part of the pod: the container
// environment/arguments/volume mounts plus the pod volumes they require.
type Container struct {
	Env          []corev1.EnvVar
	Args         []string
	VolumeMounts []corev1.VolumeMount
	Volumes      []corev1.Volume
}

const configVolumeName = "config-volume"

// ContainerFor returns the type specific container configuration. It mirrors
// roles/prometheusexporter/exporters/<type>/container.yml.j2 and volumes.yml.j2.
func ContainerFor(r Resolved) (Container, error) {
	switch r.Type {
	case monitoringv1alpha1.ExporterTypeMemcached:
		return Container{
			Args: []string{fmt.Sprintf("--memcached.address=%s:%d", r.DBHost, r.DBPort)},
		}, nil

	case monitoringv1alpha1.ExporterTypeRedis:
		c := Container{
			Env: []corev1.EnvVar{
				{Name: "REDIS_ADDR", Value: fmt.Sprintf("%s:%d", r.DBHost, r.DBPort)},
			},
		}
		if r.DBCheckKeys != "" {
			c.Env = append(c.Env, corev1.EnvVar{Name: "REDIS_EXPORTER_CHECK_KEYS", Value: r.DBCheckKeys})
		}
		return c, nil

	case monitoringv1alpha1.ExporterTypeMySQL, monitoringv1alpha1.ExporterTypePostgreSQL:
		return Container{
			Env: []corev1.EnvVar{
				{
					Name: "DATA_SOURCE_NAME",
					ValueFrom: &corev1.EnvVarSource{
						SecretKeyRef: &corev1.SecretKeySelector{
							LocalObjectReference: corev1.LocalObjectReference{Name: r.DBConnectionStringSecretName},
							Key:                  "DATA_SOURCE_NAME",
						},
					},
				},
			},
		}, nil

	case monitoringv1alpha1.ExporterTypeSphinx:
		return Container{
			Args: []string{
				fmt.Sprintf("--sphinx.address=%s", r.DBHost),
				fmt.Sprintf("--sphinx.port=%d", r.DBPort),
			},
		}, nil

	case monitoringv1alpha1.ExporterTypeES:
		return Container{
			Args: []string{
				fmt.Sprintf("--es.uri=%s:%d", r.DBHost, r.DBPort),
				"--es.all",
			},
		}, nil

	case monitoringv1alpha1.ExporterTypeManticore:
		return Container{
			Env: []corev1.EnvVar{
				{Name: "MANTICORE_HOST", Value: r.DBHost},
				{Name: "MANTICORE_PORT", Value: strconv.Itoa(int(r.DBPort))},
			},
		}, nil

	case monitoringv1alpha1.ExporterTypeCloudwatch:
		return Container{
			Env: []corev1.EnvVar{
				{
					Name: "AWS_ACCESS_KEY_ID",
					ValueFrom: &corev1.EnvVarSource{
						SecretKeyRef: &corev1.SecretKeySelector{
							LocalObjectReference: corev1.LocalObjectReference{Name: r.AWSCredentialsSecretName},
							Key:                  "AWS_ACCESS_KEY_ID",
						},
					},
				},
				{
					Name: "AWS_SECRET_ACCESS_KEY",
					ValueFrom: &corev1.EnvVarSource{
						SecretKeyRef: &corev1.SecretKeySelector{
							LocalObjectReference: corev1.LocalObjectReference{Name: r.AWSCredentialsSecretName},
							Key:                  "AWS_SECRET_ACCESS_KEY",
						},
					},
				},
			},
			VolumeMounts: []corev1.VolumeMount{
				{Name: configVolumeName, MountPath: "/config/", ReadOnly: true},
			},
			Volumes: []corev1.Volume{
				{
					Name: configVolumeName,
					VolumeSource: corev1.VolumeSource{
						ConfigMap: &corev1.ConfigMapVolumeSource{
							LocalObjectReference: corev1.LocalObjectReference{Name: r.ConfigurationConfigMapName},
							Items:                []corev1.KeyToPath{{Key: "config.yml", Path: "config.yml"}},
						},
					},
				},
			},
		}, nil

	case monitoringv1alpha1.ExporterTypeProbe:
		c := Container{
			Args: []string{
				"--config.file=/etc/blackbox_exporter/config.yml",
				fmt.Sprintf("--log.level=%s", r.LogLevel),
			},
			VolumeMounts: []corev1.VolumeMount{
				{Name: configVolumeName, MountPath: "/etc/blackbox_exporter", ReadOnly: true},
			},
		}
		items := []corev1.KeyToPath{{Key: "config.yml", Path: "config.yml"}}
		if r.ConfigurationSecretName != "" {
			c.Volumes = []corev1.Volume{{
				Name: configVolumeName,
				VolumeSource: corev1.VolumeSource{
					Secret: &corev1.SecretVolumeSource{
						SecretName: r.ConfigurationSecretName,
						Items:      items,
					},
				},
			}}
		} else {
			c.Volumes = []corev1.Volume{{
				Name: configVolumeName,
				VolumeSource: corev1.VolumeSource{
					ConfigMap: &corev1.ConfigMapVolumeSource{
						LocalObjectReference: corev1.LocalObjectReference{Name: r.ConfigurationConfigMapName},
						Items:                items,
					},
				},
			}}
		}
		return c, nil

	case monitoringv1alpha1.ExporterTypeSendgrid:
		return Container{
			Env: []corev1.EnvVar{
				{
					Name: "SENDGRID_USER_NAME",
					ValueFrom: &corev1.EnvVarSource{
						SecretKeyRef: &corev1.SecretKeySelector{
							LocalObjectReference: corev1.LocalObjectReference{Name: r.SendgridCredentialsSecretName},
							Key:                  "SENDGRID_USER_NAME",
						},
					},
				},
				{
					Name: "SENDGRID_API_KEY",
					ValueFrom: &corev1.EnvVarSource{
						SecretKeyRef: &corev1.SecretKeySelector{
							LocalObjectReference: corev1.LocalObjectReference{Name: r.SendgridCredentialsSecretName},
							Key:                  "SENDGRID_API_KEY",
						},
					},
				},
				// The exporter is fed the Python-style boolean the Ansible
				// templates rendered ("True"/"False"); keep it identical so the
				// workload sees exactly the same value as before the port.
				{Name: "SENDGRID_ACCUMULATED_METRICS", Value: pythonBool(r.SendgridAccumulatedMetrics)},
				{Name: "SENDGRID_LOCATION", Value: r.SendgridLocation},
				{Name: "SENDGRID_TIME_OFFSET", Value: strconv.Itoa(int(r.SendgridTimeOffset))},
			},
		}, nil
	}

	return Container{}, fmt.Errorf("unsupported prometheus exporter type: %q", r.Type)
}

// pythonBool renders a boolean the way the Jinja templates did.
func pythonBool(b bool) string {
	if b {
		return "True"
	}
	return "False"
}
