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
	"bytes"
	"context"
	"io"
	"os"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/klog/v2/textlogger"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"

	configv1beta1 "github.com/projectsveltos/addon-controller/api/v1beta1"
	libsveltosv1beta1 "github.com/projectsveltos/libsveltos/api/v1beta1"
	"github.com/projectsveltos/sveltosctl/internal/commands/show"
	"github.com/projectsveltos/sveltosctl/internal/utils"
)

var _ = Describe("PendingFeatures", func() {
	var namespace string
	var clusterName string
	var profileName string

	BeforeEach(func() {
		namespace = namePrefix + randomString()
		clusterName = randomString()
		profileName = randomString()
	})

	// generatePendingClusterSummary returns a ClusterSummary, owned by a profile of the given kind,
	// for the cluster identified by namespace/clusterName/clusterType, with the given pending features.
	generatePendingClusterSummary := func(namespace, clusterName, profileKind, profileName string,
		pendingFeatures ...configv1beta1.PendingFeature) *configv1beta1.ClusterSummary {

		return &configv1beta1.ClusterSummary{
			ObjectMeta: metav1.ObjectMeta{
				Namespace: namespace,
				Name:      randomString(),
				Labels: map[string]string{
					configv1beta1.ClusterNameLabel: clusterName,
					configv1beta1.ClusterTypeLabel: string(libsveltosv1beta1.ClusterTypeCapi),
				},
				OwnerReferences: []metav1.OwnerReference{
					{
						APIVersion: configv1beta1.GroupVersion.String(),
						Kind:       profileKind,
						Name:       profileName,
					},
				},
			},
			Spec: configv1beta1.ClusterSummarySpec{
				ClusterNamespace: namespace,
				ClusterName:      clusterName,
				ClusterType:      libsveltosv1beta1.ClusterTypeCapi,
			},
			Status: configv1beta1.ClusterSummaryStatus{
				PendingFeatures: pendingFeatures,
			},
		}
	}

	helmPendingFeature := func(releaseNamespace, releaseName, detail string) configv1beta1.PendingFeature {
		return configv1beta1.PendingFeature{
			FeatureID: libsveltosv1beta1.FeatureHelm,
			Reason:    configv1beta1.PendingReasonConfigurationChanged,
			Items: []configv1beta1.PendingItem{
				{
					Kind:      "HelmChart",
					Namespace: releaseNamespace,
					Name:      releaseName,
					Change:    configv1beta1.PendingChangeChanged,
					Detail:    detail,
				},
			},
		}
	}

	// runPendingFeatures runs show pending-features against the given objects and returns what it printed
	runPendingFeatures := func(filter show.PendingFeaturesFilter, objects ...client.Object) string {
		scheme, err := utils.GetScheme()
		Expect(err).To(BeNil())
		c := fake.NewClientBuilder().WithScheme(scheme).WithObjects(objects...).Build()

		utils.InitalizeManagementClusterAcces(scheme, nil, nil, c)

		old := os.Stdout
		r, w, _ := os.Pipe()
		os.Stdout = w

		err = show.DisplayPendingFeatures(context.TODO(), &filter,
			textlogger.NewLogger(textlogger.NewConfig(textlogger.Verbosity(1))))
		Expect(err).To(BeNil())

		w.Close()
		var buf bytes.Buffer
		_, err = io.Copy(&buf, r)
		Expect(err).To(BeNil())
		os.Stdout = old

		return buf.String()
	}

	// findPendingLine returns the output line containing all the passed strings, or "" if there is none
	findPendingLine := func(output string, contains ...string) string {
		for _, line := range strings.Split(output, "\n") {
			found := true
			for i := range contains {
				if !strings.Contains(line, contains[i]) {
					found = false
					break
				}
			}
			if found {
				return line
			}
		}
		return ""
	}

	It("show pending-features lists the items that changed, with the change and its detail", func() {
		itemNamespace := "default"
		resources := configv1beta1.PendingFeature{
			FeatureID: libsveltosv1beta1.FeatureResources,
			Reason:    configv1beta1.PendingReasonConfigurationChanged,
			Items: []configv1beta1.PendingItem{
				{Kind: "ConfigMap", Namespace: itemNamespace, Name: "policy", Change: configv1beta1.PendingChangeChanged},
				{Kind: "Secret", Namespace: itemNamespace, Name: "imported", Change: configv1beta1.PendingChangeAdded,
					Detail: "referenced in templateResourceRefs"},
			},
		}

		clusterSummary := generatePendingClusterSummary(namespace, clusterName, configv1beta1.ClusterProfileKind,
			profileName,
			helmPendingFeature("kyverno", "kyverno-latest", "version: 3.7.1 -> 3.7.2; values changed"), resources)

		output := runPendingFeatures(show.PendingFeaturesFilter{}, clusterSummary)

		clusterInfo := namespace + "/" + clusterName
		profile := "ClusterProfile/" + profileName
		Expect(hasRow(output, clusterInfo, profile, "Helm", "ConfigurationChanged", "HelmChart", "kyverno",
			"kyverno-latest", "Changed (version: 3.7.1 -> 3.7.2; values changed)")).To(BeTrue(), output)
		Expect(hasRow(output, clusterInfo, profile, "Resources", "ConfigurationChanged", "ConfigMap", itemNamespace,
			"policy", "Changed")).To(BeTrue(), output)
		Expect(hasRow(output, clusterInfo, profile, "Resources", "ConfigurationChanged", "Secret", itemNamespace,
			"imported", "Added (referenced in templateResourceRefs)")).To(BeTrue(), output)
	})

	It("show pending-features shows a feature with no items on one row, with its message", func() {
		message := "the change is not in a referenced resource"
		kustomize := configv1beta1.PendingFeature{
			FeatureID: libsveltosv1beta1.FeatureKustomize,
			Reason:    configv1beta1.PendingReasonConfigurationChanged,
			Message:   &message,
		}
		resources := configv1beta1.PendingFeature{
			FeatureID: libsveltosv1beta1.FeatureResources,
			Reason:    configv1beta1.PendingReasonNotDeployed,
		}

		clusterSummary := generatePendingClusterSummary(namespace, clusterName, configv1beta1.ClusterProfileKind,
			profileName, kustomize, resources)

		output := runPendingFeatures(show.PendingFeaturesFilter{}, clusterSummary)

		profile := "ClusterProfile/" + profileName
		clusterInfo := namespace + "/" + clusterName
		Expect(hasRow(output, clusterInfo, profile, "Kustomize", "ConfigurationChanged", "-", "-", "-",
			message)).To(BeTrue(), output)
		Expect(hasRow(output, clusterInfo, profile, "Resources", "NotDeployed", "-", "-", "-", "-")).To(BeTrue(), output)
	})

	It("show pending-features shows - for an item without a namespace", func() {
		pending := configv1beta1.PendingFeature{
			FeatureID: libsveltosv1beta1.FeatureKustomize,
			Reason:    configv1beta1.PendingReasonConfigurationChanged,
			Items: []configv1beta1.PendingItem{
				{Kind: "GitRepository", Name: "flux-source", Change: configv1beta1.PendingChangeRemoved},
			},
		}

		clusterSummary := generatePendingClusterSummary(namespace, clusterName, configv1beta1.ClusterProfileKind,
			profileName, pending)

		output := runPendingFeatures(show.PendingFeaturesFilter{}, clusterSummary)

		Expect(hasRow(output, namespace+"/"+clusterName, "ClusterProfile/"+profileName, "Kustomize",
			"ConfigurationChanged", "GitRepository", "-", "flux-source", "Removed")).To(BeTrue(), output)
	})

	It("show pending-features shows a Profile as Profile/name", func() {
		clusterSummary := generatePendingClusterSummary(namespace, clusterName, configv1beta1.ProfileKind,
			profileName, helmPendingFeature("nginx", "ingress", ""))

		output := runPendingFeatures(show.PendingFeaturesFilter{}, clusterSummary)

		Expect(hasRow(output, namespace+"/"+clusterName, "Profile/"+profileName, "Helm", "ConfigurationChanged",
			"HelmChart", "nginx", "ingress", "Changed")).To(BeTrue(), output)
	})

	It("show pending-features notes when the list of items is incomplete", func() {
		pending := helmPendingFeature("nginx", "ingress", "")
		pending.ItemsTruncated = true

		clusterSummary := generatePendingClusterSummary(namespace, clusterName, configv1beta1.ClusterProfileKind,
			profileName, pending)

		output := runPendingFeatures(show.PendingFeaturesFilter{}, clusterSummary)

		Expect(findPendingLine(output, "Note:", namespace+"/"+clusterName, profileName, "Helm",
			"list of items is incomplete")).ToNot(BeEmpty(), output)
	})

	It("show pending-features explains an empty table", func() {
		clusterSummary := generatePendingClusterSummary(namespace, clusterName, configv1beta1.ClusterProfileKind,
			profileName)

		output := runPendingFeatures(show.PendingFeaturesFilter{}, clusterSummary)

		Expect(findPendingLine(output, "Note: no pending features")).ToNot(BeEmpty(), output)
		Expect(output).ToNot(ContainSubstring(profileName))
	})

	It("show pending-features does not note an empty table when something is pending", func() {
		clusterSummary := generatePendingClusterSummary(namespace, clusterName, configv1beta1.ClusterProfileKind,
			profileName, helmPendingFeature("nginx", "ingress", ""))

		output := runPendingFeatures(show.PendingFeaturesFilter{}, clusterSummary)

		Expect(output).ToNot(ContainSubstring("no pending features"))
	})

	It("show pending-features filters by profile, cluster and namespace", func() {
		otherProfileName := randomString()
		otherClusterName := randomString()
		otherNamespace := namePrefix + randomString()

		clusterSummary := generatePendingClusterSummary(namespace, clusterName, configv1beta1.ClusterProfileKind,
			profileName, helmPendingFeature("nginx", "ingress", ""))
		otherProfile := generatePendingClusterSummary(namespace, clusterName, configv1beta1.ClusterProfileKind,
			otherProfileName, helmPendingFeature("kyverno", "kyverno", ""))
		otherCluster := generatePendingClusterSummary(namespace, otherClusterName, configv1beta1.ClusterProfileKind,
			profileName, helmPendingFeature("cilium", "cilium", ""))
		otherNs := generatePendingClusterSummary(otherNamespace, clusterName, configv1beta1.ClusterProfileKind,
			profileName, helmPendingFeature("calico", "calico", ""))
		objects := []client.Object{clusterSummary, otherProfile, otherCluster, otherNs}

		output := runPendingFeatures(show.PendingFeaturesFilter{Profile: otherProfileName}, objects...)
		Expect(output).To(ContainSubstring("kyverno"))
		Expect(output).ToNot(ContainSubstring("ingress"))

		output = runPendingFeatures(show.PendingFeaturesFilter{Namespace: namespace, Cluster: otherClusterName}, objects...)
		Expect(output).To(ContainSubstring("cilium"))
		Expect(output).ToNot(ContainSubstring("ingress"))

		output = runPendingFeatures(show.PendingFeaturesFilter{Namespace: otherNamespace}, objects...)
		Expect(output).To(ContainSubstring("calico"))
		Expect(output).ToNot(ContainSubstring("ingress"))
	})

	It("show pending-features sorts by cluster, then profile, then feature", func() {
		first := generatePendingClusterSummary(namespace, "a-cluster", configv1beta1.ClusterProfileKind,
			"b-profile",
			helmPendingFeature("nginx", "ingress", ""))
		second := generatePendingClusterSummary(namespace, "a-cluster", configv1beta1.ClusterProfileKind,
			"c-profile",
			helmPendingFeature("kyverno", "kyverno", ""))
		third := generatePendingClusterSummary(namespace, "b-cluster", configv1beta1.ClusterProfileKind,
			"a-profile",
			helmPendingFeature("cilium", "cilium", ""))

		output := runPendingFeatures(show.PendingFeaturesFilter{}, third, second, first)

		Expect(strings.Index(output, "ingress")).To(BeNumerically("<", strings.Index(output, "kyverno")))
		Expect(strings.Index(output, "kyverno")).To(BeNumerically("<", strings.Index(output, "cilium")))
	})
})
