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

package exporter

import (
	"embed"
	"fmt"
	"strings"

	monitoringv1alpha1 "github.com/3scale-sre/prometheus-exporter-operator/api/v1alpha1"
)

// The dashboards are the exact JSON the Ansible implementation rendered: the
// Jinja escapes were resolved once and the two dynamic values were replaced
// with placeholders. Editing a dashboard stays a JSON diff.
//
//go:embed dashboards/*.json
var dashboards embed.FS

const (
	namespacePlaceholder = "__NAMESPACE__"
	labelPlaceholder     = "__PROBE_TARGET_LABEL__"
)

// DashboardJSON returns the grafana dashboard of the given exporter type, with
// the namespace and the probe target label substituted.
func DashboardJSON(dashboard monitoringv1alpha1.ExporterType, namespace, probeTargetLabel string) (string, error) {
	raw, err := dashboards.ReadFile(fmt.Sprintf("dashboards/%s.json", dashboard))
	if err != nil {
		return "", fmt.Errorf("no grafana dashboard for exporter type %q: %w", dashboard, err)
	}
	out := strings.ReplaceAll(string(raw), namespacePlaceholder, namespace)
	out = strings.ReplaceAll(out, labelPlaceholder, probeTargetLabel)
	return out, nil
}
