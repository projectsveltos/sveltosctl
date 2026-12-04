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
	"context"
	"flag"
	"fmt"
	"os"
	"sort"
	"strings"

	"github.com/docopt/docopt-go"
	"github.com/go-logr/logr"
	"github.com/olekukonko/tablewriter"

	configv1beta1 "github.com/projectsveltos/addon-controller/api/v1beta1"
	logs "github.com/projectsveltos/libsveltos/lib/logsettings"
	"github.com/projectsveltos/sveltosctl/internal/utils"
)

// PendingFeaturesFilter selects which pending features are displayed. An empty field matches everything.
type PendingFeaturesFilter struct {
	Namespace   string
	Cluster     string
	ClusterType string
	Profile     string
}

// pendingFeatureEntry is a feature with changes not deployed yet, with the cluster and the
// profile it belongs to.
type pendingFeatureEntry struct {
	cluster string
	profile string
	pending *configv1beta1.PendingFeature
}

var (
	// cluster represents the cluster => namespace/name
	// profile represents the profile => kind/name
	// feature is the feature (Helm, Resources, Kustomize) with changes not deployed yet
	// reason is why the feature has pending changes
	// kind is the kind of the changed item (HelmChart for a helm chart)
	// namespace and name identify the changed item
	// change is what happened to the item, with the detail when there is one
	genPendingFeatureRow = func(cluster, profile, feature, reason, kind, namespace, name, change string) []string {
		return []string{
			cluster,
			profile,
			feature,
			reason,
			kind,
			namespace,
			name,
			change,
		}
	}
)

func displayPendingFeatures(ctx context.Context, filter *PendingFeaturesFilter, logger logr.Logger) error {
	table := tablewriter.NewWriter(os.Stdout)
	table.Header("CLUSTER", "PROFILE", "FEATURE", "REASON", "KIND", "NAMESPACE", "NAME", "CHANGE")

	entries, err := collectPendingFeatures(ctx, filter, logger)
	if err != nil {
		return err
	}

	notes := []string{}
	for i := range entries {
		if err := appendPendingFeatureRows(&entries[i], table); err != nil {
			return err
		}
		if entries[i].pending.ItemsTruncated {
			notes = append(notes, fmt.Sprintf(
				"Note: %s %s %s: more than %d items changed, so the list of items is incomplete.",
				entries[i].cluster, entries[i].profile, entries[i].pending.FeatureID,
				configv1beta1.MaxPendingItems))
		}
	}

	if err := table.Render(); err != nil {
		return err
	}

	if len(entries) == 0 {
		notes = append(notes, "Note: no pending features. Pending features are reported only while reconciliation "+
			"is suspended (for instance because the cluster is paused).")
	}

	for i := range notes {
		//nolint: forbidigo // print the note under the table
		fmt.Println(notes[i])
	}

	return nil
}

// collectPendingFeatures returns the features with changes not deployed yet of the ClusterSummaries
// matching the filter. The selection by cluster is done by the API server. Sorted by cluster, then
// profile and finally feature.
func collectPendingFeatures(ctx context.Context, filter *PendingFeaturesFilter,
	logger logr.Logger) ([]pendingFeatureEntry, error) {

	instance := utils.GetAccessInstance()

	clusterSummaries, err := instance.ListClusterSummaries(ctx, filter.Namespace, filter.Cluster,
		filter.ClusterType, logger)
	if err != nil {
		return nil, err
	}

	entries := []pendingFeatureEntry{}
	for i := range clusterSummaries.Items {
		clusterSummary := &clusterSummaries.Items[i]
		if len(clusterSummary.Status.PendingFeatures) == 0 {
			continue
		}

		ownerRef, err := configv1beta1.GetProfileOwnerReference(clusterSummary)
		if err != nil {
			logger.V(logs.LogDebug).Info(fmt.Sprintf("Skipping ClusterSummary %s/%s: %v",
				clusterSummary.Namespace, clusterSummary.Name, err))
			continue
		}
		if filter.Profile != "" && ownerRef.Name != filter.Profile {
			continue
		}

		cluster := fmt.Sprintf("%s/%s", clusterSummary.Spec.ClusterNamespace, clusterSummary.Spec.ClusterName)
		profile := formatProfile(ownerRef.Kind, ownerRef.Name)
		for j := range clusterSummary.Status.PendingFeatures {
			entries = append(entries, pendingFeatureEntry{
				cluster: cluster,
				profile: profile,
				pending: &clusterSummary.Status.PendingFeatures[j],
			})
		}
	}

	sortPendingFeatureEntries(entries)

	return entries, nil
}

func sortPendingFeatureEntries(entries []pendingFeatureEntry) {
	sort.Slice(entries, func(i, j int) bool {
		if entries[i].cluster != entries[j].cluster {
			return entries[i].cluster < entries[j].cluster
		}
		if entries[i].profile != entries[j].profile {
			return entries[i].profile < entries[j].profile
		}
		return entries[i].pending.FeatureID < entries[j].pending.FeatureID
	})
}

// appendPendingFeatureRows adds to the table one row for each changed item of the feature. A feature
// with no items gets a single row, with its message (if any) in place of the change.
func appendPendingFeatureRows(entry *pendingFeatureEntry, table *tablewriter.Table) error {
	pending := entry.pending
	feature := string(pending.FeatureID)
	reason := string(pending.Reason)

	if len(pending.Items) == 0 {
		message := noValue
		if pending.Message != nil && *pending.Message != "" {
			message = *pending.Message
		}

		return table.Append(genPendingFeatureRow(entry.cluster, entry.profile, feature, reason,
			noValue, noValue, noValue, message))
	}

	for i := range pending.Items {
		item := &pending.Items[i]
		if err := table.Append(genPendingFeatureRow(entry.cluster, entry.profile, feature, reason,
			item.Kind, valueOrNone(item.Namespace), item.Name, formatPendingChange(item))); err != nil {
			return err
		}
	}

	return nil
}

// formatPendingChange returns the change, followed by the detail in parentheses when there is one
func formatPendingChange(item *configv1beta1.PendingItem) string {
	if item.Detail == "" {
		return string(item.Change)
	}

	return fmt.Sprintf("%s (%s)", item.Change, item.Detail)
}

// PendingFeatures shows the features with changes not deployed yet
func PendingFeatures(ctx context.Context, args []string, logger logr.Logger) error { //nolint: dupl // same filters as the other show commands
	doc := `Usage:
  sveltosctl show pending-features [options] [--namespace=<name>] [--cluster=<name>] [--cluster-type=<type>] [--profile=<name>] [--verbose]

     --namespace=<name>      Show pending features of clusters in this namespace.
                             If not specified all namespaces are considered.
     --cluster=<name>        Show pending features of cluster with name.
                             If not specified all cluster names are considered.
     --cluster-type=<type>   Show pending features of clusters with this type
                             (Capi or Sveltos). If not specified all cluster types are considered.
     --profile=<name>        Show only the pending features of the (Cluster)Profile with this name.
                             If not specified all profiles are considered.

Options:
  -h --help                  Show this screen.
     --verbose               Verbose mode. Print each step.

Description:
  The show pending-features command shows the features (Helm, Resources, Kustomize) with changes not
  deployed yet, because reconciliation is suspended (for instance the cluster is paused). It shows
  what will be deployed once reconciliation resumes.
  For each feature the reason is displayed, and the items that changed (Helm charts, referenced
  ConfigMaps and Secrets, sources) when they can be established. When the change cannot be attributed
  to an item (profile settings, content fetched from a remote URL) a message explains it.
`
	parsedArgs, err := docopt.ParseArgs(doc, nil, "1.0")
	if err != nil {
		logger.V(logs.LogInfo).Error(err, "failed to parse args")
		return fmt.Errorf(
			"invalid option: 'sveltosctl %s'. Use flag '--help' to read about a specific subcommand. Error: %w",
			strings.Join(args, " "),
			err,
		)
	}
	if len(parsedArgs) == 0 {
		return nil
	}

	_ = flag.Lookup("v").Value.Set(fmt.Sprint(logs.LogInfo))
	verbose := parsedArgs["--verbose"].(bool)
	if verbose {
		err = flag.Lookup("v").Value.Set(fmt.Sprint(logs.LogDebug))
		if err != nil {
			return err
		}
	}

	filter := &PendingFeaturesFilter{}
	if passedNamespace := parsedArgs["--namespace"]; passedNamespace != nil {
		filter.Namespace = passedNamespace.(string)
	}
	if passedCluster := parsedArgs["--cluster"]; passedCluster != nil {
		filter.Cluster = passedCluster.(string)
	}
	if passedClusterType := parsedArgs["--cluster-type"]; passedClusterType != nil {
		filter.ClusterType = passedClusterType.(string)
	}
	if passedProfile := parsedArgs["--profile"]; passedProfile != nil {
		filter.Profile = passedProfile.(string)
	}

	return displayPendingFeatures(ctx, filter, logger)
}
