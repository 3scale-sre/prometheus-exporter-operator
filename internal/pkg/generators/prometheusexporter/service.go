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

package prometheusexporter

import (
	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/util/intstr"
)

func (gen *Generator) service() *corev1.Service {
	name := gen.resourceName()

	return &corev1.Service{
		ObjectMeta: metav1.ObjectMeta{
			Name:      name,
			Namespace: gen.namespace,
			Labels:    gen.labels,
		},
		Spec: corev1.ServiceSpec{
			Type:     corev1.ServiceTypeClusterIP,
			Selector: gen.selectorLabels(),
			Ports: []corev1.ServicePort{
				{
					Name: metricsPortName,
					// Stated explicitly: the API server defaults it to TCP, and a
					// desired state that omits a defaulted field makes the
					// reconciler fight the default on every pass.
					Protocol:   corev1.ProtocolTCP,
					Port:       gen.resolved.Port,
					TargetPort: intstr.FromInt32(gen.resolved.Port),
				},
			},
		},
	}
}
