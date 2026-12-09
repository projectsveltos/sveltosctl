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

package show_test

import (
	"strings"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"github.com/projectsveltos/sveltosctl/internal/commands/show"
)

// hasRow returns true if the table in output has a row whose cells, in order, are exactly the passed ones.
// It compares whole cells: a substring of a cell is not a match.
func hasRow(output string, cells ...string) bool {
	for _, line := range strings.Split(output, "\n") {
		if !strings.HasPrefix(line, "│") {
			continue
		}

		rowCells := strings.Split(strings.Trim(line, "│"), "│")
		if len(rowCells) != len(cells) {
			continue
		}

		matches := true
		for i := range rowCells {
			if strings.TrimSpace(rowCells[i]) != cells[i] {
				matches = false
				break
			}
		}
		if matches {
			return true
		}
	}

	return false
}

var _ = Describe("Format", func() {
	It("FormatKind returns the kind in kubectl notation", func() {
		Expect(show.FormatKind("", "Pod")).To(Equal("Pod"))
		Expect(show.FormatKind("apps", "Deployment")).To(Equal("Deployment.apps"))
		Expect(show.FormatKind("kyverno.io", "ClusterPolicy")).To(Equal("ClusterPolicy.kyverno.io"))
	})

	It("FormatProfile returns kind/name", func() {
		Expect(show.FormatProfile("ClusterProfile", "deploy-kyverno")).To(Equal("ClusterProfile/deploy-kyverno"))
		Expect(show.FormatProfile("Profile", "team-a")).To(Equal("Profile/team-a"))
	})

	It("FormatTime returns RFC3339 in UTC, and - when the time is not set", func() {
		t := metav1.NewTime(time.Date(2026, 10, 10, 10, 56, 21, 0, time.FixedZone("CEST", 2*60*60)))
		Expect(show.FormatTime(&t)).To(Equal("2026-10-10T08:56:21Z"))

		Expect(show.FormatTime(nil)).To(Equal("-"))
		Expect(show.FormatTime(&metav1.Time{})).To(Equal("-"))
	})

	It("ValueOrNone returns - for an empty value", func() {
		Expect(show.ValueOrNone("")).To(Equal("-"))
		Expect(show.ValueOrNone("default")).To(Equal("default"))
	})

	It("hasRow compares whole cells", func() {
		output := "│ default/c │ Pod │ -         │ nginx │\n"
		Expect(hasRow(output, "default/c", "Pod", "-", "nginx")).To(BeTrue())
		Expect(hasRow(output, "default/c", "Po", "-", "nginx")).To(BeFalse())
		Expect(hasRow(output, "default/c", "Pod", "-")).To(BeFalse())
	})
})
