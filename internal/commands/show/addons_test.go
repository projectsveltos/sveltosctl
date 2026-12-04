/*
Copyright 2022. projectsveltos.io. All rights reserved.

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
	"bytes"
	"context"
	"fmt"
	"io"
	"os"
	"strings"
	"time"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/klog/v2/textlogger"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	configv1beta1 "github.com/projectsveltos/addon-controller/api/v1beta1"
	"github.com/projectsveltos/sveltosctl/internal/commands/show"
	"github.com/projectsveltos/sveltosctl/internal/utils"
)

var _ = Describe("AddOnss", func() {
	var clusterConfiguration *configv1beta1.ClusterConfiguration
	var ns *corev1.Namespace

	BeforeEach(func() {
		namespace := namePrefix + randomString()

		clusterConfiguration = &configv1beta1.ClusterConfiguration{
			ObjectMeta: metav1.ObjectMeta{
				Namespace: namespace,
				Name:      randomString(),
			},
		}

		ns = &corev1.Namespace{
			ObjectMeta: metav1.ObjectMeta{
				Name: namespace,
			},
		}
	})

	It("show addons displays deployed helm charts", func() {
		clusterProfileName1 := randomString()
		charts1 := []configv1beta1.Chart{
			*generateChart(), *generateChart(),
		}
		clusterConfiguration = addDeployedHelmCharts(clusterConfiguration, clusterProfileName1, charts1)

		clusterProfileName2 := randomString()
		charts2 := []configv1beta1.Chart{
			*generateChart(), *generateChart(), *generateChart(),
		}
		clusterConfiguration = addDeployedHelmCharts(clusterConfiguration, clusterProfileName2, charts2)

		old := os.Stdout // keep backup of the real stdout
		r, w, _ := os.Pipe()
		os.Stdout = w

		initObjects := []client.Object{ns, clusterConfiguration}

		scheme, err := utils.GetScheme()
		Expect(err).To(BeNil())
		c := fake.NewClientBuilder().WithScheme(scheme).WithObjects(initObjects...).Build()

		utils.InitalizeManagementClusterAcces(scheme, nil, nil, c)
		err = show.DisplayAddOns(context.TODO(), "", "", "", false, false,
			textlogger.NewLogger(textlogger.NewConfig(textlogger.Verbosity(1))))
		Expect(err).To(BeNil())

		clusterInfo := fmt.Sprintf("%s/%s", clusterConfiguration.Namespace, clusterConfiguration.Name)

		w.Close()
		var buf bytes.Buffer
		_, err = io.Copy(&buf, r)
		Expect(err).To(BeNil())

		/*
			// This is an example of how the table needs to look like
			+-------------------------------------+--------------------+-----------+-----------+----------------+---------+----------------------+-----------------+
			|               CLUSTER               |      PROFILES      |   KIND    | NAMESPACE |      NAME      | VERSION |         TIME         | DEPLOYMENT TYPE |
			+-------------------------------------+--------------------+-----------+-----------+----------------+---------+----------------------+-----------------+
			| default/sveltos-management-workload | ClusterProfile/cp1 | HelmChart | kyverno   | kyverno-latest | v2.5.0  | 2022-09-30T18:48:45Z | Managed cluster |
			+-------------------------------------+--------------------+-----------+-----------+----------------+---------+----------------------+-----------------+
		*/

		lines := strings.Split(buf.String(), "\n")
		verifyCharts(lines, clusterInfo, clusterProfileName1, charts1)
		verifyCharts(lines, clusterInfo, clusterProfileName2, charts2)

		// A helm chart is a HelmChart, the profile is kind/name and the time is RFC3339 in UTC
		chart := &charts1[0]
		Expect(hasRow(buf.String(), clusterInfo, "ClusterProfile/"+clusterProfileName1, "HelmChart", chart.Namespace,
			chart.ReleaseName, chart.ChartVersion, chart.LastAppliedTime.UTC().Format(time.RFC3339),
			"Managed cluster")).To(BeTrue(), buf.String())

		os.Stdout = old
	})

	It("show addons with --helm-charts displays only helm charts and not resources", func() {
		clusterProfileName := randomString()
		charts := []configv1beta1.Chart{
			*generateChart(), *generateChart(),
		}
		resources := []configv1beta1.DeployedResource{
			*generateResource(), *generateResource(),
		}
		clusterConfiguration = addDeployedHelmCharts(clusterConfiguration, clusterProfileName, charts)
		clusterConfiguration = addDeployedResources(clusterConfiguration, clusterProfileName, resources)

		old := os.Stdout
		r, w, _ := os.Pipe()
		os.Stdout = w

		initObjects := []client.Object{ns, clusterConfiguration}

		scheme, err := utils.GetScheme()
		Expect(err).To(BeNil())
		c := fake.NewClientBuilder().WithScheme(scheme).WithObjects(initObjects...).Build()

		utils.InitalizeManagementClusterAcces(scheme, nil, nil, c)
		err = show.DisplayAddOns(context.TODO(), "", "", "", true, false,
			textlogger.NewLogger(textlogger.NewConfig(textlogger.Verbosity(1))))
		Expect(err).To(BeNil())

		clusterInfo := fmt.Sprintf("%s/%s", clusterConfiguration.Namespace, clusterConfiguration.Name)

		w.Close()
		var buf bytes.Buffer
		_, err = io.Copy(&buf, r)
		Expect(err).To(BeNil())

		lines := strings.Split(buf.String(), "\n")
		verifyCharts(lines, clusterInfo, clusterProfileName, charts)

		// resources must not appear in the output
		for i := range resources {
			for _, line := range lines {
				if strings.Contains(line, clusterInfo) &&
					strings.Contains(line, resources[i].Namespace) &&
					strings.Contains(line, resources[i].Name) {
					Fail(fmt.Sprintf("resource %s/%s should not appear when --helm-charts is set",
						resources[i].Namespace, resources[i].Name))
				}
			}
		}

		os.Stdout = old
	})

	It("show addonss display deployed resources", func() {
		clusterProfileName1 := randomString()
		resource1 := []configv1beta1.DeployedResource{
			*generateResource(), *generateResource(), *generateResource(),
		}
		clusterConfiguration = addDeployedResources(clusterConfiguration, clusterProfileName1, resource1)

		clusterProfileName2 := randomString()
		resource2 := []configv1beta1.DeployedResource{
			*generateResource(), *generateResource(), *generateResource(),
		}
		clusterConfiguration = addDeployedResources(clusterConfiguration, clusterProfileName2, resource2)

		old := os.Stdout // keep backup of the real stdout
		r, w, _ := os.Pipe()
		os.Stdout = w

		initObjects := []client.Object{ns, clusterConfiguration}

		scheme, err := utils.GetScheme()
		Expect(err).To(BeNil())
		c := fake.NewClientBuilder().WithScheme(scheme).WithObjects(initObjects...).Build()

		utils.InitalizeManagementClusterAcces(scheme, nil, nil, c)
		err = show.DisplayAddOns(context.TODO(), "", "", "", false, false,
			textlogger.NewLogger(textlogger.NewConfig(textlogger.Verbosity(1))))
		Expect(err).To(BeNil())

		clusterInfo := fmt.Sprintf("%s/%s", clusterConfiguration.Namespace, clusterConfiguration.Name)

		w.Close()
		var buf bytes.Buffer
		_, err = io.Copy(&buf, r)
		Expect(err).To(BeNil())

		/*
			// This is an example of how the table needs to look like
			+-------------------------------------+--------------------+------+-----------+-------+---------+----------------------+-----------------+
			|               CLUSTER               |      PROFILES      | KIND | NAMESPACE | NAME  | VERSION |         TIME         | DEPLOYMENT TYPE |
			+-------------------------------------+--------------------+------+-----------+-------+---------+----------------------+-----------------+
			| default/sveltos-management-workload | ClusterProfile/cp2 | Pod  | default   | nginx | -       | 2022-09-30T20:41:05Z | Managed cluster |
			+-------------------------------------+--------------------+------+-----------+-------+---------+----------------------+-----------------+
		*/

		lines := strings.Split(buf.String(), "\n")
		verifyResources(lines, clusterInfo, clusterProfileName1, resource1)
		verifyResources(lines, clusterInfo, clusterProfileName2, resource2)

		// The kind is in kubectl notation and a resource has no version: - is displayed
		deployed := &resource1[0]
		Expect(hasRow(buf.String(), clusterInfo, "ClusterProfile/"+clusterProfileName1,
			show.FormatKind(deployed.Group, deployed.Kind), deployed.Namespace, deployed.Name, "-",
			deployed.LastAppliedTime.UTC().Format(time.RFC3339), "Managed cluster")).To(BeTrue(), buf.String())

		os.Stdout = old
	})
})

func verifyCharts(lines []string, clusterInfo, clusterProfileName string,
	charts []configv1beta1.Chart) {

	for i := range charts {
		verifyChart(lines, clusterInfo, clusterProfileName, &charts[i])
	}
}

func verifyChart(lines []string, clusterInfo, clusterProfileName string,
	chart *configv1beta1.Chart) {

	found := false
	for i := range lines {
		if strings.Contains(lines[i], clusterInfo) &&
			strings.Contains(lines[i], clusterProfileName) &&
			strings.Contains(lines[i], chart.Namespace) &&
			strings.Contains(lines[i], chart.ReleaseName) {

			found = true
			break
		}
	}
	if found != true {
		By(fmt.Sprintf("Failed to verify chart %s/%s", chart.Namespace, chart.ReleaseName))
		By(fmt.Sprintf("Results: %v", lines))
	}
	Expect(found).To(BeTrue())
}

func verifyResources(lines []string, clusterInfo, clusterProfileName string,
	resources []configv1beta1.DeployedResource) {

	for i := range resources {
		verifyResource(lines, clusterInfo, clusterProfileName, &resources[i])
	}
}

func verifyResource(lines []string, clusterInfo, clusterProfileName string,
	resource *configv1beta1.DeployedResource) {

	found := false
	for i := range lines {
		if strings.Contains(lines[i], clusterInfo) &&
			strings.Contains(lines[i], clusterProfileName) &&
			strings.Contains(lines[i], resource.Namespace) &&
			strings.Contains(lines[i], resource.Name) &&
			strings.Contains(lines[i], resource.Group) &&
			strings.Contains(lines[i], resource.Kind) {

			found = true
			break
		}
	}
	if found != true {
		By(fmt.Sprintf("Failed to verify resource %s/%s", resource.Namespace, resource.Name))
		By(fmt.Sprintf("Results: %v", lines))
	}
	Expect(found).To(BeTrue())
}
