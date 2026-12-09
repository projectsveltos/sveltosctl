/*
Copyright 2026. projectsveltos.io. All rights reserved.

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
package show

import (
	"fmt"
	"time"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// Every show command displaying resources, helm charts or profiles formats them with the
// functions below, so that the same thing looks the same in every table.

const (
	// noValue is displayed in a column which does not apply to a row, or whose value is empty
	noValue = "-"

	// helmChartKind is the kind displayed for a helm chart (release) deployed by Sveltos
	helmChartKind = "HelmChart"
)

// valueOrNone returns noValue when value is empty
func valueOrNone(value string) string {
	if value == "" {
		return noValue
	}

	return value
}

// formatKind returns the resource kind in kubectl notation: Kind.group, or Kind for the core group
func formatKind(group, kind string) string {
	if group == "" {
		return kind
	}

	return fmt.Sprintf("%s.%s", kind, group)
}

// formatProfile returns the profile as kind/name. Kind is ClusterProfile or Profile.
// A Profile is not qualified with its namespace: it is the namespace of the clusters it is deployed in.
func formatProfile(kind, name string) string {
	return fmt.Sprintf("%s/%s", kind, name)
}

// formatTime returns the time in RFC3339, in UTC, or noValue when the time is not set
func formatTime(t *metav1.Time) string {
	if t == nil || t.IsZero() {
		return noValue
	}

	return t.UTC().Format(time.RFC3339)
}
