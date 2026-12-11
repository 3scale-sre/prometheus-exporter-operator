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
	"github.com/3scale-sre/basereconciler/resource"
	appsv1 "k8s.io/api/apps/v1"
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/util/intstr"
	"k8s.io/utils/ptr"
	"sigs.k8s.io/controller-runtime/pkg/client"

	"github.com/3scale-sre/prometheus-exporter-operator/internal/pkg/exporter"
)

const metricsPortName = "metrics"

func (gen *Generator) deployment() *resource.Template[*appsv1.Deployment] {
	return resource.NewTemplate(func(client.Object) (*appsv1.Deployment, error) {
		container, err := exporter.ContainerFor(gen.resolved)
		if err != nil {
			return nil, err
		}
		return gen.deploymentObject(container), nil
	})
}

func (gen *Generator) deploymentObject(container exporter.Container) *appsv1.Deployment {
	name := gen.resourceName()

	return &appsv1.Deployment{
		ObjectMeta: metav1.ObjectMeta{
			Name:      name,
			Namespace: gen.namespace,
			Labels:    gen.labels,
		},
		Spec: appsv1.DeploymentSpec{
			Replicas: ptr.To[int32](1),
			Selector: &metav1.LabelSelector{MatchLabels: gen.selectorLabels()},
			Template: corev1.PodTemplateSpec{
				ObjectMeta: metav1.ObjectMeta{Labels: gen.labels},
				Spec: corev1.PodSpec{
					Containers: []corev1.Container{
						{
							Name:            name,
							Image:           gen.resolved.Image,
							ImagePullPolicy: corev1.PullIfNotPresent,
							Ports: []corev1.ContainerPort{
								{
									Name:          metricsPortName,
									ContainerPort: gen.resolved.Port,
									Protocol:      corev1.ProtocolTCP,
								},
							},
							LivenessProbe:  tcpProbe(gen.resolved.Liveness),
							ReadinessProbe: tcpProbe(gen.resolved.Readiness),
							Resources:      gen.resolved.Resources,
							Env:            container.Env,
							Args:           container.Args,
							VolumeMounts:   container.VolumeMounts,
						},
					},
					NodeSelector: gen.spec.NodeSelector,
					Tolerations:  gen.spec.Tolerations,
					Volumes:      container.Volumes,
				},
			},
		},
	}
}

func tcpProbe(p exporter.Probe) *corev1.Probe {
	return &corev1.Probe{
		ProbeHandler: corev1.ProbeHandler{
			TCPSocket: &corev1.TCPSocketAction{Port: intstr.FromString(metricsPortName)},
		},
		TimeoutSeconds:   p.TimeoutSeconds,
		PeriodSeconds:    p.PeriodSeconds,
		SuccessThreshold: p.SuccessThreshold,
		FailureThreshold: p.FailureThreshold,
	}
}
