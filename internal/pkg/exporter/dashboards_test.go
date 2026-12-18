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
	"encoding/json"
	"io/fs"
	"testing"
)

// legacyPanelTypes are the Angular-era panel types Grafana only renders by
// auto-migrating them in the browser.
var legacyPanelTypes = map[string]bool{"graph": true, "singlestat": true, "table-old": true}

func TestEmbeddedDashboardsAreModern(t *testing.T) {
	files, err := fs.Glob(dashboards, "dashboards/*.json")
	if err != nil || len(files) == 0 {
		t.Fatalf("no embedded dashboards found (err=%v)", err)
	}

	for _, file := range files {
		t.Run(file, func(t *testing.T) {
			raw, err := dashboards.ReadFile(file)
			if err != nil {
				t.Fatal(err)
			}

			var dashboard struct {
				Panels []panel `json:"panels"`
			}
			if err := json.Unmarshal(raw, &dashboard); err != nil {
				t.Fatalf("invalid JSON: %v", err)
			}

			var check func(panels []panel)
			check = func(panels []panel) {
				for _, p := range panels {
					if legacyPanelTypes[p.Type] {
						t.Errorf("panel %d %q has legacy type %q", p.ID, p.Title, p.Type)
					}
					if p.Type == "heatmap" && p.DataFormat != "" {
						t.Errorf("panel %d %q is a legacy heatmap (dataFormat=%q)", p.ID, p.Title, p.DataFormat)
					}
					check(p.Panels)
				}
			}
			check(dashboard.Panels)
		})
	}
}

type panel struct {
	ID         int     `json:"id"`
	Title      string  `json:"title"`
	Type       string  `json:"type"`
	DataFormat string  `json:"dataFormat"`
	Panels     []panel `json:"panels"`
}
